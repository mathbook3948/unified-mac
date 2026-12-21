# 테스트

## 실행하기

```sh
mise run quick
```

`quick`은 차례로 다음을 실행해요. 하나라도 실패하면 멈춰요.

1. `gofmt -l .`: 포맷이 안 맞는 파일이 없어야 해요.
2. `go vet ./...`
3. `go test ./...`
4. `ast-grep scan --no-ignore hidden`: `guards/`의 규칙 검사
5. `ast-grep test --skip-snapshot-tests`: `guard-tests/`의 규칙 테스트

패키지 하나만 돌릴 때는 Go 명령을 직접 써요.

```sh
go test ./internal/menubar/
```

## 무엇을 테스트하나

`awake`와 `macos` 테스트는 실제 macOS를 건드려요. 충전 제한을 바꿨다가 되돌리고, 설정 값을 쓰고, 메뉴 막대에 색을 칠해 봐요. 해당 기능이 없는 Mac에서는 건너뛰어요. 나머지 패키지는 macOS 상태를 건드리지 않는 단위 테스트예요.

| 패키지 | 다루는 것 |
|---|---|
| `clipboard` | 기록 정렬·합치기·고정·개수 제한, 제외 규칙, 디스크 저장, 표시 제목 |
| `clipui` | 팝업 키 처리와 목록 표시(`screen` 가짜 사용) |
| `keymap` | `hidutil` 인자 생성과 키 이름 해석 |
| `menubar` | 구역 전환과 다시 숨기기, 앱 목록 plist 왕복, Hider와 저널의 비정상 종료 복구, 시스템 항목 |
| `barui` | 구역별 막대 데이터, 메뉴 막대 클릭 판정, 숨기기 실패 복구, 스냅샷 처리 |
| `config` | 기본값 위 덮어쓰기와 저장 |
| `settingsui` | ID로 화면 찾기 |
| `awake` | assertion이 `Stop` 전까지 `pmset`에 보이는지(실제 macOS에서 실행) |
| `macos` | Objective-C 값 변환, 단축키 해석, 배터리·충전 제한·pasteboard·설정 값·메뉴 막대 색칠 래퍼(실제 macOS에서 실행) |

`menubar`는 `Store`, `HostPrefs`, `Applier` 인터페이스에 가짜를 넣어, 실제 Control Center 설정을 바꾸지 않고 숨기기와 복구를 확인해요.

## Git 훅

`mise install`이 `core.hooksPath`를 `.githooks`로 바꿔요.

- `commit-msg`: 커밋 제목이 Conventional Commits(`feat`, `fix`, `docs`, `ci` 등)를 따르는지 확인해요.
- `pre-push`: 푸시 전에 `mise run quick`을 돌려요.

## CI

| 워크플로 | 언제 | 하는 일 |
|---|---|---|
| `check.yml` | PR, `main` 푸시 | `macos-latest`에서 `mise run quick` |
| `pr-title.yml` | PR 열기·수정 | PR 제목을 `commit-msg` 훅으로 검사 |
| `release.yml` | `v*` 태그 푸시 | 검사, 빌드, GitHub Release 업로드 |

모든 워크플로는 액션을 커밋 SHA로 고정하고, `actions/checkout`에 `persist-credentials: false`를 붙여요. 두 번째는 `guards/workflows.yml`이 검사해요.
