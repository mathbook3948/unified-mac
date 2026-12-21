# 설치

## 요구 사항

- macOS 26 이상(`Info.plist`의 `LSMinimumSystemVersion`)
- 메뉴 막대의 앱 항목 숨기기는 macOS 27의 MenuBarAgent를 기준으로 만들었어요.
- 충전 제한은 내장 배터리가 있는 Mac에서만 돼요.
- [mise](https://mise.jdx.dev). Go 1.27.5와 ast-grep 0.51.3은 mise가 설치해요.
- Xcode Command Line Tools(`codesign`). cgo는 쓰지 않아요.

## 소스에서 빌드하기

1. 저장소를 받아요.

   ```sh
   git clone https://github.com/mathbook3948/unified-mac.git
   cd unified-mac
   ```

2. 도구를 설치해요. `postinstall` 훅이 `git config core.hooksPath .githooks`도 설정해요.

   ```sh
   mise install
   ```

3. 앱 번들을 만들어요. `build/UnifiedMac.app`에 바이너리, `Info.plist`, 아이콘을 넣고 애드혹 서명해요.

   ```sh
   mise run app
   ```

4. 앱을 열어요.

   ```sh
   open build/UnifiedMac.app
   ```

환경 변수나 외부 서비스는 필요 없어요.

## 권한 허용하기

메뉴 막대 아이콘 › **설정…** › **일반** › **권한**에서 허용해요.

| 권한 | 쓰는 곳 | 없으면 |
|---|---|---|
| 손쉬운 사용(앱 설정에는 “시스템 및 앱 보호 기능 오버라이드”로 보여요) | 클립보드 항목 바로 붙여넣기, 숨긴 메뉴 막대 항목 누르기 | 복사만 되고 붙여넣기는 안 돼요 |
| 화면 기록 | 숨긴 항목 막대에 그릴 메뉴 막대 항목 스냅샷 | 항목이 앱 아이콘으로 보여요 |
| Control Center 설정 파일 | 다른 앱의 메뉴 막대 항목 숨기기 | 시스템 항목만 숨길 수 있어요 |

Control Center 설정 파일은 **파일 선택…**을 누르고 `group.com.apple.controlcenter.plist`를 골라 허용해요. 앱은 이 파일 하나에만 접근해요.

`mise run app`으로 다시 빌드해도 서명 요구 사항(`designated => identifier "io.github.mathbook3948.unifiedmac"`)이 같아서, 이미 허용한 권한은 유지돼요.

## 동작 확인하기

- 메뉴 막대에 UnifiedMac 아이콘이 보여요.
- `⇧⌘C`를 누르면 마우스 위치에 클립보드 기록 팝업이 떠요.
- 대시보드에서 **잠자기 방지**를 켜고 터미널에서 확인해요.

  ```sh
  pmset -g assertions | grep "UnifiedMac keep awake"
  ```

- 키 리매핑이 적용됐는지 확인해요.

  ```sh
  hidutil property --get UserKeyMapping
  ```

## 파일 위치

| 경로 | 내용 |
|---|---|
| `~/Library/Application Support/UnifiedMac/config.json` | 모든 설정 |
| `~/Library/Application Support/UnifiedMac/clipboard/` | 클립보드 기록(`index.json`, `items/`) |
| `~/Library/Application Support/UnifiedMac/menubar-hidden.json` | 메뉴 막대에서 숨긴 앱과 시스템 항목 기록 |

예전 버전은 시스템 항목을 `menubar-hidden-system.json`에 따로 적었어요. 지금 버전은 이 파일도 읽고, 다음에 기록을 쓸 때 `menubar-hidden.json` 하나로 합친 뒤 지워요.

## 릴리스하기

`main`에 있는 커밋에 `v*` 태그를 올리면 `release.yml`이 GitHub Release를 만들어요.

```sh
git tag v0.2.0
git push origin v0.2.0
```

워크플로가 하는 일은 다음과 같아요.

1. 태그가 `main`의 조상인지 확인해요. 아니면 멈춰요.
2. `mise run quick`을 통과시켜요.
3. 태그에서 `v`를 뗀 값을 `CFBundleShortVersionString`에, 실행 번호를 `CFBundleVersion`에 넣어요.
4. `mise run app`으로 빌드하고 `UnifiedMac-<태그>.zip`으로 묶어 Release에 올려요.

## 릴리스 받아서 설치하기

1. [Releases](https://github.com/mathbook3948/unified-mac/releases)에서 `UnifiedMac-<태그>.zip`을 받아 풀어요.
2. `UnifiedMac.app`을 `/Applications`로 옮겨요.
3. 앱은 애드혹 서명만 돼 있어서 처음 열 때 Gatekeeper가 막아요. 시스템 설정 › 개인정보 보호 및 보안에서 **그래도 열기**를 눌러요.
