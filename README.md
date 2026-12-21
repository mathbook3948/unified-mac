# UnifiedMac

클립보드 기록, 키 리매핑, 배터리 충전 제한, 잠자기 방지, 메뉴 막대 아이콘 숨기기를 한데 모은 macOS 메뉴 막대 앱이에요. Go로 만들었고, UI와 런루프는 [purego](https://github.com/ebitengine/purego)로 AppKit을 직접 불러요.

## 📚 문서

| | |
|---|---|
| [⚙️ 아키텍처](docs/architecture.md) | 시스템 설계, 구성 요소, 흐름 |
| [📁 구조](docs/structure.md) | 폴더 구성과 각 패키지의 책임 |
| [🚀 설치](docs/installation.md) | 요구 사항, 빌드, 실행, 릴리스 |
| [🧠 기술 결정](docs/decisions.md) | 트레이드오프와 설계 이유 |
| [📖 사용법](docs/usage.md) | 기능별 사용 흐름과 단축키 |
| [🧪 테스트](docs/testing.md) | 검사 실행 방법과 CI |

---

## 소개

메뉴 막대 아이콘 하나에 Mac을 쓰며 매일 손대는 다섯 가지를 모았어요.

- **클립보드 기록**: 복사한 텍스트, 이미지, 파일을 최근 200개까지 저장하고 `⇧⌘C`로 마우스 위치에 띄워요. 검색, 고정, 바로 붙여넣기, 서식 없이 붙여넣기를 지원해요.
- **키 리매핑**: 키보드마다 키를 바꿔요. 기본값은 내장 키보드의 오른쪽 `⌘`를 `F19`로 바꿔 한/영 전환 키로 쓰는 설정이에요.
- **배터리 충전 제한**: macOS가 허용하는 값 중에서 충전 상한을 골라요. 설정은 재시동 후에도 유지돼요.
- **잠자기 방지**: 스위치 하나로 Mac과 디스플레이가 잠들지 않게 해요. 시간 제한은 없어요.
- **메뉴 막대 아이콘 숨기기**: 다른 앱과 시스템 항목을 보이는 항목, 숨긴 항목, 항상 숨긴 항목 세 구역으로 나누고, 빈 메뉴 막대를 클릭하면 숨긴 항목을 막대 아래 줄에 보여 줘요.

## 빠른 시작

```sh
git clone https://github.com/mathbook3948/unified-mac.git
cd unified-mac
mise install
mise run app
open build/UnifiedMac.app
```

메뉴 막대에 아이콘이 생기면 클릭해서 대시보드를 열고, **설정…**(`⌘,`) › **일반**에서 권한을 허용해요.

## 사용 기술

- **언어**: Go 1.27
- **macOS 연동**: purego(cgo 없이 AppKit, Foundation, IOKit, CoreFoundation 호출), `hidutil`(키 리매핑), PowerUI 비공개 프레임워크(충전 제한)
- **설정 파일**: JSON, `howett.net/plist`(Control Center 앱 목록 바이너리 plist)
- **도구**: mise(도구 설치·작업 실행), ast-grep(코드 규칙 검사)
- **CI**: GitHub Actions(`macos-latest`)

## 설치 요약

1. [mise](https://mise.jdx.dev)를 설치해요.
2. `mise install`로 Go와 ast-grep을 받아요.
3. `mise run app`으로 `build/UnifiedMac.app`을 만들고 열어요.

빌드된 앱은 `v*` 태그를 올리면 [GitHub Releases](https://github.com/mathbook3948/unified-mac/releases)에도 올라가요. 자세한 내용은 [설치 문서](docs/installation.md)에 있어요.

## 아키텍처 요약

`cmd/unifiedmac`이 설정 파일을 읽고 기능별 패키지를 묶은 뒤 `macos.Run`에 메인 스레드를 넘겨요. 기능 로직(`clipboard`, `keymap`, `menubar`, `config`)은 macOS를 모르는 순수 Go로 두고, 화면과 시스템 호출은 `internal/macos`와 `*ui` 패키지가 맡아요. 그래서 대부분의 동작을 macOS 없이 단위 테스트할 수 있어요. 자세한 내용은 [아키텍처 문서](docs/architecture.md)에 있어요.

## 프로젝트 구조

```
cmd/unifiedmac/     앱 진입점, 대시보드, 일반·배터리·키보드 설정 화면, 아이콘
internal/
  awake/            잠자기 방지(IOPMAssertion)
  keymap/           키보드별 리매핑(hidutil)
  clipboard/        클립보드 기록 모델과 디스크 저장
  clipui/           클립보드 팝업과 설정 화면
  menubar/          메뉴 막대 숨기기 모델(구역, 앱 목록, 저널)
  barui/            메뉴 막대 숨기기 화면과 동작
  settingsui/       설정 창 하나에 모든 기능의 화면을 모음
  config/           config.json 읽기·쓰기
  macos/            purego로 부르는 AppKit·IOKit 래퍼
guards/             ast-grep 규칙
guard-tests/        ast-grep 규칙 테스트
.github/workflows/  check, pr-title, release
```

자세한 내용은 [구조 문서](docs/structure.md)에 있어요.
