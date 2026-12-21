# 구조

```
.
├── cmd/unifiedmac/
│   ├── main.go          진입점, 설정 읽기·쓰기, 기능 연결
│   ├── dashboard.go     메뉴 막대 아이콘을 누르면 뜨는 팝오버
│   ├── settings.go      일반·배터리·키보드 설정 화면
│   ├── Info.plist       앱 번들 정보(번들 ID, 최소 macOS 버전, LSUIElement)
│   └── icon/            앱 아이콘(.icns, .svg)과 메뉴 막대 아이콘(.png, .svg)
├── internal/
│   ├── awake/           잠자기 방지
│   ├── keymap/          키보드별 리매핑
│   ├── clipboard/       클립보드 기록 모델과 저장
│   ├── clipui/          클립보드 팝업과 설정 화면
│   ├── menubar/         메뉴 막대 숨기기 모델
│   ├── barui/           메뉴 막대 숨기기 화면과 동작
│   ├── settingsui/      설정 창
│   ├── config/          config.json
│   └── macos/           purego 플랫폼 래퍼
├── guards/              ast-grep 규칙
├── guard-tests/         ast-grep 규칙 테스트
├── .githooks/           commit-msg, pre-push
├── .github/
│   ├── workflows/       check.yml, pr-title.yml, release.yml
│   └── pull_request_template.md
├── mise.toml            도구 버전과 작업(quick, app)
└── sgconfig.yml         ast-grep 설정
```

## 패키지별 책임

### `cmd/unifiedmac`

앱을 조립하는 곳이에요. 설정을 읽고, 기능 패키지를 만들고, 설정 창에 화면을 붙이고, `macos.Run`으로 넘겨요. 기능이 하나뿐인 작은 화면(일반, 배터리, 키보드)과 대시보드도 여기 있어요. 기능의 규칙은 여기 두지 않아요.

### `internal/awake`

purego로 IOKit을 직접 불러 IOPMAssertion 하나를 만들고 풀어요. 상태는 `*awake.Session`이 있느냐 없느냐로만 표현해요.

### `internal/keymap`

`Keyboard`(USB 제조사·제품 ID와 리매핑 목록)와 `hidutil` 호출을 맡아요. 키 이름(`caps_lock`, `right_command`, `f19` 등)과 HID usage 코드를 대응시키는 표가 있어요.

### `internal/clipboard`

클립보드 기록의 규칙이에요.

- `history.go`: 최신순 정렬, 고정, 같은 복사 합치기, 개수 제한
- `capture.go`: 제외 규칙과 제목 붙이기
- `store.go`: `index.json`과 `items/<id>.json`
- `display.go`: 줄바꿈과 탭을 기호로 바꾼 한 줄 제목
- `settings.go`: 설정 값과 기본값

### `internal/clipui`

`clipboard`를 화면에 붙여요. pasteboard 감시, 전역 단축키, 팝업의 키 처리(`view.go`), 설정 화면을 맡아요. `view.go`는 `screen` 인터페이스로 팝업을 다뤄서 테스트할 수 있어요.

### `internal/menubar`

메뉴 막대 숨기기의 규칙이에요. AppKit을 부르지 않아요.

- `sections.go`: 세 구역과 지금 보이는 범위, 다시 숨기기 타이머
- `allowlist.go`: Control Center 앱 목록 plist 해석과 `isAllowed` 변경
- `hider.go`: 앱 항목 숨기기
- `system.go`: 시스템 항목 숨기기
- `journal.go`: 숨긴 것을 기록해 비정상 종료 뒤 되돌림
- `look.go`: 메뉴 막대 색칠 설정

### `internal/barui`

`menubar`를 화면과 macOS에 붙여요. 마우스 올림·스크롤·클릭 감지, 숨긴 항목 막대, 항목 스냅샷, 단축키, 숨기기가 적용되지 않을 때 MenuBarAgent를 다시 시작하는 복구(`recovery.go`), 설정 화면(`settings.go`, `hiddenlist.go`, `look.go`)을 맡아요.

### `internal/settingsui`

설정 창 하나에 각 기능이 `Pane`을 붙이면 사이드바에 나열해요. `Open(id)`로 특정 화면을 열고, `Refresh`로 다른 곳에서 바뀐 값을 다시 그려요.

### `internal/macos`

purego로 Objective-C 런타임과 C 함수를 부르는 래퍼예요. 이 패키지 밖에서는 Objective-C 메시지를 직접 보내지 않아요. 내보낸 함수는 `Do`를 빼고 모두 메인 스레드에서 불러야 해요. 파일은 대략 macOS 기능 단위로 나뉘어요(`pasteboard.go`, `hotkey.go`, `charge.go`, `battery.go`, `ax.go`, `popover.go`, `historypopup.go` 등).

### `guards`, `guard-tests`

ast-grep 규칙과 그 테스트예요.

- `no-comments.yml`: 내보낸 선언의 문서 주석과 `// ast-grep-ignore`가 붙은 주석 말고는 Go 주석을 막아요.
- `workflows.yml`: 워크플로의 `actions/checkout`에 `persist-credentials: false`가 없으면 막아요.

## 두지 말아야 할 것

- `clipboard`, `keymap`, `menubar`, `config`에 `macos` import를 넣지 않아요. 플랫폼 호출이 필요하면 인터페이스로 받아요.
- Objective-C 메시지는 `internal/macos`에서만 보내요. `awake`처럼 C 함수 몇 개만 쓰는 패키지는 purego를 직접 써요.
