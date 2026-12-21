# 아키텍처

UnifiedMac은 프로세스 하나로 도는 메뉴 막대 앱이에요. Dock 아이콘 없이(`LSUIElement`, `SetAccessory`) 메뉴 막대 아이콘 하나와 설정 창 하나를 띄워요.

## 층 나누기

코드는 세 층으로 나뉘어요.

| 층 | 패키지 | 하는 일 |
|---|---|---|
| 모델 | `clipboard`, `keymap`, `menubar`, `config` | 기능의 규칙과 상태. `internal/macos`를 import하지 않음 |
| 화면 | `clipui`, `barui`, `settingsui`, `cmd/unifiedmac` | 모델을 화면과 이어 붙이고 사용자 입력을 모델로 넘김 |
| 플랫폼 | `macos`, `awake` | purego로 AppKit, Foundation, IOKit, PowerUI를 부르는 얇은 래퍼. `awake`는 IOKit 함수 두 개만 쓰는 작은 패키지라 따로 있음 |

모델 층은 macOS 호출을 인터페이스로 받아요. 예를 들어 `menubar.Hider`는 `Store` 인터페이스로 앱 목록을 읽고 쓰고, `menubar.SystemHider`는 `HostPrefs` 인터페이스로 Control Center 설정을 만져요. 테스트는 이 인터페이스에 가짜를 끼워 macOS 없이 돌아요.

## 시작과 종료 흐름

`cmd/unifiedmac/main.go`의 `main`이 순서대로 해요.

1. `config.Load`로 `~/Library/Application Support/UnifiedMac/config.json`을 읽어요. 파일이 없으면 기본값을 써 두고 그 값을 써요.
2. `clipui.New`가 디스크의 클립보드 기록 목록을 읽어요. 내용은 필요할 때 읽어요.
3. `barui.New`가 메뉴 막대 숨기기를 준비해요.
4. 각 기능이 설정 창에 화면(`settingsui.Pane`)을 붙여요.
5. `macos.Run`이 메인 스레드를 AppKit에 넘겨요. 런루프가 뜨면 상태 아이콘과 팝오버를 만들고, 키 리매핑을 적용하고, 클립보드 감시와 메뉴 막대 숨기기를 시작해요.

종료할 때는 `macos.Run`의 두 번째 콜백이 키 리매핑을 지우고, 설정에 따라 클립보드 기록을 지우고, 숨겼던 메뉴 막대 항목을 모두 되돌려요.

## 스레드 모델

AppKit은 프로세스의 첫 스레드에서만 돌아요. `internal/macos`는 `init`에서 메인 스레드를 잡고, 내보낸 함수는 모두 메인 스레드에서 부른다는 전제로 짜여 있어요.

- 다른 고루틴은 `macos.Do(fn)`으로 일을 메인 스레드에 넘겨요. `Do`는 순서를 지키고 기다리지 않아요.
- 클립보드는 고루틴이 0.5초마다 `Do`로 확인을 넘기고, 메인 스레드에서 `PasteboardChangeCount`가 바뀌었을 때만 읽어요.
- 메뉴 막대 숨기기는 5초마다 `reapply`를 `Do`에 넘겨, 다른 곳에서 바뀐 앱 목록을 다시 맞춰요.
- 함수마다 자체 autorelease pool을 비워요. Go에서 부른 호출은 AppKit이 만든 pool 밖에서 돌기 때문이에요.

## 기능별 흐름

### 클립보드 기록

1. pasteboard가 바뀌었으면 `ReadPasteboard`가 모든 타입과 데이터를 읽어요.
2. `clipboard.Capture`가 제외 규칙(비밀번호 같은 pasteboard 타입, 앱, 정규식)을 적용하고 제목을 붙여요.
3. `History`가 같은 내용을 한 항목으로 합치고(`ContentID`), 고정 항목을 위에 두고, 고정하지 않은 항목을 `Size`개까지만 남겨요.
4. `Store`가 `index.json`에 목록을, `items/<id>.json`에 항목별 내용을 써요.
5. 팝업에서 항목을 고르면 pasteboard에 다시 쓰고, 팝업을 닫아요. 붙여넣기면 0.1초 뒤에 앞에 있는 앱으로 `⌘V`를 보내요(손쉬운 사용 권한 필요).

### 키 리매핑

`keymap.Apply`가 키보드마다 `hidutil property --matching {VendorID, ProductID} --set {UserKeyMapping}`을 실행해요. 이 매핑은 키보드를 빼거나 재시동하면 사라지므로 앱이 시작할 때마다 다시 적용하고, 종료할 때 빈 매핑으로 지워요.

### 배터리 충전 제한

`macos.ChargeLimits`, `ChargeLimit`, `SetChargeLimit`이 PowerUI 비공개 프레임워크의 `PowerUISmartChargeClient`를 불러요. 시스템 설정의 충전 제한과 같은 값을 쓰므로 macOS가 재시동 후에도 유지해요. 내장 배터리가 없으면(`AppleSmartBattery` 서비스가 없으면) `ErrNoBattery`를 돌려줘요.

### 잠자기 방지

`awake.Start`가 `PreventUserIdleDisplaySleep` 종류의 IOPMAssertion을 만들고, `Stop`이 풀어요. `pmset -g assertions`에 `UnifiedMac keep awake`로 보여요.

### 메뉴 막대 숨기기

macOS 27에서는 MenuBarAgent가 메뉴 막대를 그려서, 넓은 상태 항목으로 다른 아이콘을 밀어내는 방식이 더는 통하지 않아요. 그래서 숨기는 대상에 따라 두 경로를 써요.

- **앱 항목**: Control Center의 앱 목록(`group.com.apple.controlcenter.plist`의 `AllowListKey`)에서 앱의 `isAllowed`만 바꿔요. 시스템 설정 › 메뉴 막대 › 메뉴 막대에 허용 스위치와 같은 값이에요. 이 파일은 다른 앱의 그룹 컨테이너에 있어서, 사용자가 파일 선택 창에서 직접 골라 접근을 허락해야 해요. 앱은 그 북마크를 `config.json`의 `allowListAccess`에 저장해요.
- **시스템 항목**(Wi-Fi, 사운드 등): `com.apple.controlcenter`의 호스트별 정수 설정을 숨김 값으로 바꾸고, 되돌릴 때 원래 값을 넣어요. 접근 허락이 필요 없어요.

`menubar.Sections`가 지금 어느 구역까지 보이는지 정하고, `menubar.Split`이 숨길 목록을 앱과 시스템 항목으로 나눠 각 Hider에 넘겨요. 두 Hider는 바꾸기 전에 `menubar-hidden.json` 저널에 기록하고, 되돌린 뒤에만 지워요. 앱이 비정상 종료돼도 다음 실행 때 저널을 보고 되돌릴 수 있고, 사용자가 시스템 설정에서 직접 끈 항목을 앱이 켜는 일도 없어요.

숨긴 항목을 보여 주는 막대(`macos.HiddenBar`)는 항목을 숨기기 직전에 화면 기록 권한으로 찍어 둔 스냅샷을 그려요. 막대의 항목을 클릭하면 손쉬운 사용 API로 원래 앱의 항목을 눌러요(`MenuBarItem.Press`).

## 설정 저장

`config.Config` 하나가 앱이 실행 사이에 기억하는 모든 값이에요.

```json
{
  "keyboards": [...],
  "clipboard": {...},
  "menuBar": {...},
  "allowListAccess": "..."
}
```

`config.Load`는 파일 내용을 기본값 위에 키 단위로 덮어써요. 파일에 없는 키는 기본값을 유지하고, 목록은 통째로 바뀌어요. 그래서 새 버전이 설정을 추가해도 기존 파일을 고칠 필요가 없어요. `Save`는 임시 파일에 쓴 뒤 `rename`으로 바꿔 끼워, 중간에 꺼져도 파일이 깨지지 않아요.
