# UnifiedMac

Maccy, Karabiner, AlDente, Amphetamine, Thaw에서 쓰는 기능만 모은 macOS 메뉴바 앱. Go로 만들고, UI와 런루프는 purego로 AppKit을 직접 부른다.

## 작업 방식

- 간단하지 않은 작업은 `.claude/skills/rigor-mode/SKILL.md`를 읽고 그 절차를 따른다.
- 커밋 전에 `mise run quick`을 통과시킨다.
- 도구는 mise로 설치한다.
- macOS API는 purego로 부른다.
- 기능 하나를 브랜치 하나, PR 하나로 올린다. 커밋 제목과 PR 제목은 Conventional Commits를 따른다.
