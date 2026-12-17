# agentconfigpinbaran - pin the agent configs a repo carries

**An `agentpin` CLI that hashes every agent config file in a repository (`.mcp.json`, `CLAUDE.md`, `AGENTS.md`, `.cursorrules`, `GEMINI.md`, `.clinerules/`, `.claude/settings*.json`, `.cursor/rules/*.mdc`, `.github/copilot-instructions.md`), scans them for invisible unicode, flags unpinned `npx`/`uvx` MCP servers, and installs git hooks that refuse a silently modified repo.**

```bash
go build -o agentpin .
./agentpin init
./agentpin verify --strict-pins
./agentpin diff
./agentpin update CLAUDE.md
./agentpin hook install
```

Single Go binary, standard library only. No network, no account.

## The problem it solves

Agent config files are code: opening a folder can load an MCP server or a rule file that runs commands. A worm that drops one into 345 repositories in 44 minutes only needs one careless `git pull`. An invisible character in a `CLAUDE.md` can hide an instruction from a human reviewer. And an MCP server referenced with `@latest` changes under you without a diff.

## What you get

- **`init`** - walks the repo (never through `.git`, `node_modules`, `vendor`, `target`; symlinks skipped) and writes `.agentpin.lock.json` with the SHA-256, size and line count of every tracked config.
- **`verify [--strict-pins]`** - re-hashes and reports `MODIFIED` / `ADDED` / `REMOVED`. With `--strict-pins` it also fails on:
  - invisible unicode (zero-width, bidi controls, the tag block, soft hyphen) with `file:line:column U+XXXX`;
  - `npx`/`uvx` MCP servers without a pinned version, or with `@latest`.
- **`diff`** - a compact before/after (bytes and hash prefix) per changed file.
- **`update FILE`** - re-pin one file after you reviewed it.
- **`hook install`** - executable `pre-commit` and `post-checkout` hooks that run `verify --strict-pins`; an existing hook is backed up and only replaced with `--force`.

Exit codes: `0` clean · `1` drift or a strict finding · `2` usage or a missing lock.

## Proof from this build

```
$ go vet ./...
(clean)
$ go test ./... -v
--- PASS: TestTrackedFile
--- PASS: TestBuildAndVerify
--- PASS: TestFindConfigsSkipsSymlinksAndVendor
--- PASS: TestCheckMCPServers
--- PASS: TestHashFileRejectsDirectory
--- PASS: TestIsInvisible
--- PASS: TestScanHidden
--- PASS: TestScanTracked
--- PASS: TestInstallHooksNeedsGit
--- PASS: TestInstallHooks
PASS   ok  github.com/aoodiakdiro0001-ops/agentconfigpinbaran
```

**10/10 Go tests pass**, covering tracked-file matching, the lock round trip, modification/addition/removal, symlink and `vendor` skipping, unpinned MCP detection, directory rejection, the invisible-rune set, line/column reporting, tracked scanning, and hook install/refuse/backup.

## Requirements

Go 1.22+ (only to build; the binary has no runtime dependency).

## Honest scope

- Hashes prove that a file changed, not why: review `diff` before `update`.
- The invisible-character list is a curated set, not every confusable glyph.
- Hooks run the binary by its absolute path at install time; move the binary and the hook fails closed.
- Only the documented config names are tracked - an agent file with an unusual name is not pinned.
- No network access at all.

---

# العربية - agentconfigpinbaran

**أداة `agentpin` تَحسب بصمة SHA-256 لكل ملف إعدادات وكلاء في المستودع (`.mcp.json` · `CLAUDE.md` · `AGENTS.md` · `.cursorrules` · `GEMINI.md` · `.clinerules/` · `.claude/settings*.json` · `.cursor/rules/*.mdc` · `.github/copilot-instructions.md`)، وتبحث فيها عن الأحرف المخفية، وتكشف خوادم MCP غير المثبتة بإصدار، وتثبّت Git hooks ترفض أي تعديل صامت.**

- **`init`**: يمشي على المستودع (لا يدخل `.git` أو `node_modules` أو `vendor`، ويتخطى الروابط الرمزية) ويكتب `.agentpin.lock.json` بالبصمة والحجم وعدد الأسطر.
- **`verify --strict-pins`**: يعيد الحساب ويُظهر `MODIFIED`/`ADDED`/`REMOVED`، ويفشل أيضاً عند وجود أحرف يونيكود مخفية (`file:line:column U+XXXX`) أو خادم `npx`/`uvx` غير مثبّت الإصدار أو يستخدم `@latest`.
- **`diff`** و**`update FILE`** و**`hook install`**: تثبيت `pre-commit` و`post-checkout` مع نسخة احتياطية لأي hook قديم.
- **10/10 اختبارات Go ناجحة** · `go vet` نظيف · ثنائي واحد بالمكتبة المعيارية فقط · بلا شبكة وبلا حساب.
- **النطاق بصدق:** البصمة تثبت التغيّر لا سببه فاستخدم `diff` قبل `update`؛ وقائمة الأحرف المخفية مختارة وليست شاملة؛ والخطافات تعتمد مسار الثنائي وقت التثبيت؛ والأسماء القياسية فقط تُتابع؛ بلا أي وصول للشبكة.

---

**License:** MIT © 2026 Baran Avisat - free to use, modify and redistribute with the copyright notice kept.
