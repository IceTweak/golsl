# Проверки и участие в разработке

Для всех Go-проверок, включая модульные тесты, подготовьте [нативные зависимости](install.md). Выполняйте команды из корня проекта.

```sh
./scripts/go.sh test -race -shuffle=on -count=1 ./...
./scripts/go.sh vet ./...
./scripts/go.sh test -race -tags integration -count=1 -v ./pkg/lsl

mkdir -p bin
./scripts/go.sh build -o bin/golsl ./cmd/golsl
./scripts/go.sh build -o bin/smoke ./cmd/smoke
./bin/smoke -demo ./bin/golsl
```

Тесты с тегом `integration` проверяют реальное обнаружение и передачу отсчётов. Для них нужен локальный UDP- и TCP-обмен. Smoke-тест запускает demo на свободном порту, читает HTTP и WebSocket, ждёт вытеснения старых отсчётов и проверяет завершение по SIGINT. Для существующего моста используйте `./bin/smoke -url http://127.0.0.1:8080`. Проверяйте Go-зависимости через [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) в той же среде cgo, а нативную библиотеку — по [уведомлениям liblsl](https://github.com/sccn/liblsl/security/advisories).

В отчёте об ошибке укажите ОС и архитектуру, версии Go и liblsl, режим и флаги и приложите очищенные журналы. Для сообщений об уязвимостях используйте политику безопасности. [Рекомендации для участников](https://github.com/IceTweak/golsl/blob/main/CONTRIBUTING.md) · [Политика безопасности](https://github.com/IceTweak/golsl/blob/main/SECURITY.md)

## Документация и переводы

Сохраняйте одинаковые пути страниц в `docs/en/`, `docs/ru/` и `docs/zh_CN/`. При изменениях обновляйте флаги, примеры кода и описание схемы во всех трёх версиях. Для сборки нужны Python 3.13 или новее и зависимости Python.

```sh
uv venv --python 3.13 .deps/docs-venv
uv pip install --python .deps/docs-venv/bin/python -r docs/requirements.txt
.deps/docs-venv/bin/python docs/build.py --all --strict
```

Откройте `docs/_build/<язык>/index.html` для каждого языка. Английская документация опубликована на Read the Docs. Публикация русского и китайского переводов ещё ожидается. Порядок настройки и проверки размещения приведён в [руководстве по публикации](https://github.com/IceTweak/golsl/blob/main/docs/publishing.md).

Для размещения импортируйте один и тот же репозиторий GitHub в три проекта Read the Docs. Выберите английский, русский и упрощённый китайский языки. Добавьте русский и китайский проекты в **Translations** английского проекта. Read the Docs передаёт код `en`, `ru` или `zh-cn` через `READTHEDOCS_LANGUAGE`. Все проекты используют общий `.readthedocs.yaml`. После обновления основной ветки проверьте все три сборки и переключатель языков.

## Экосистема LSL

[pylsl](https://github.com/labstreaminglayer/pylsl) позволяет принимать и публиковать потоки из Python. [LabRecorder](https://github.com/labstreaminglayer/App-LabRecorder) записывает выбранные потоки в [XDF](https://github.com/sccn/xdf/wiki/Specifications). См. [каталог устройств LSL](https://labstreaminglayer.readthedocs.io/info/supported_devices.html) и [заголовки C API liblsl](https://github.com/sccn/liblsl/tree/v1.17.7/include). В репозитории сохранены [первоначальные материалы](https://github.com/IceTweak/golsl/blob/main/docs/research.md) и [журнал проверок](https://github.com/IceTweak/golsl/blob/main/docs/testing.md).

## Ветки и теги выпусков

Ветка `main` соответствует текущей стабильной минорной версии. Разрабатывайте следующие минорные версии в `next/*`, а исправления для выпущенных версий готовьте в `releases/MAJOR.MINOR`. Для изменений в `main` и `releases/*` обязательны PR и успешные проверки CI. Единственный сопровождающий может принять PR без одобрения рецензента. Принудительная отправка изменений и удаление этих веток запрещены.

Переносите исправления в каждую затронутую ветку сопровождения отдельным PR со ссылкой на исходное исправление. Помечайте проверенный коммит ветки сопровождения неизменяемым тегом `vMAJOR.MINOR.PATCH`. Не перезаписывайте и не удаляйте тег выпуска. Для исправлений выпускайте новую патч-версию.
