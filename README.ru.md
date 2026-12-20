# golsl

[English](README.md) · [简体中文](README.zh-CN.md)

golsl показывает числовые потоки [Lab Streaming Layer](https://labstreaminglayer.readthedocs.io/info/intro.html) в локальном браузере. Нативная liblsl обнаруживает источники и передаёт данные, а мост вычисляет статистику скользящего окна и отправляет осциллограммы по WebSocket. Встроенный симулятор публикует синтетические ЭЭГ-данные для разработки и проверки.

## Установка и запуск

Нужны Go 1.26.0 или новее с актуальными исправлениями безопасности и C-компилятор. Скрипт загрузки проверяет и распаковывает liblsl 1.17.7 для macOS и Linux с glibc на arm64 и x86-64. Выполните команды из корня репозитория. [Подробная установка](docs/ru/install.md)

```sh
./scripts/bootstrap-liblsl.sh
mkdir -p bin
./scripts/go.sh build -o bin/golsl ./cmd/golsl
./bin/golsl demo
```

Откройте [EEG Monitor](http://127.0.0.1:8080/). По умолчанию восемь синтетических каналов с номинальной частотой 250 Гц проходят через реальные LSL outlet и inlet. Для остановки нажмите Ctrl+C.

| Режим | Назначение |
| --- | --- |
| `demo` | Запускает симулятор и мост в одном процессе. Режим по умолчанию. |
| `sim` | Публикует синтетический ЭЭГ-поток, например `./bin/golsl sim -source-id demo-eeg`. |
| `bridge` | Подключается к одному исходящему потоку. В другом терминале выполните `./bin/golsl bridge -source-id demo-eeg` или задайте `-name` и `-type` вместе. |

## Библиотека и документация

Экспериментальный режим `pipeline` включается явно и публикует мощности альфа/бета по LSL, без HTTP-сервера и интерфейса признаков. BCI API и схема признаков могут измениться. [Руководство по pipeline](docs/ru/bci-pipeline.md) · [Материалы source-only v0.1.0](docs/releases/v0.1.0.md)

Импортируйте `github.com/IceTweak/golsl/pkg/lsl` в Go-модуле с включённым cgo. Для публикации используйте `lsl.NewOutlet` и `Outlet.Push`, для приёма — `lsl.Connect` и `Inlet.Pull`. По окончании закройте полученные дескрипторы. [Go API и запускаемый пример](docs/ru/api.md)

[Документация](docs/ru/index.md) · [Флаги](docs/ru/configuration.md) · [Протокол HTTP и WebSocket](docs/ru/protocol.md) · [Проверки](docs/ru/contributing.md) · [Публикация в Read the Docs](docs/publishing.md)

## Ограничения и безопасность

Мост показывает ограниченное скользящее окно одного числового потока с 1–256 каналами. Для непрерывной записи используйте [LabRecorder](https://github.com/labstreaminglayer/App-LabRecorder). Мост передаёт исходные метки времени LSL без коррекции часов. Симулятор и панель предназначены для разработки и просмотра данных. Клиническая диагностика выходит за рамки проекта.

Веб-сервер по умолчанию слушает loopback. LSL использует отдельные сокеты и передаёт данные без шифрования. Используйте доверенные источники в частной сети. [Рекомендации по эксплуатации](docs/ru/operations.md) · [Политика безопасности](SECURITY.md)

## Лицензия

[MIT](LICENSE), Copyright © 2026 Roman Savoshchik. У [liblsl](https://github.com/sccn/liblsl/blob/v1.17.7/LICENSE) отдельная лицензия MIT. У [Gorilla WebSocket](vendor/github.com/gorilla/websocket/LICENSE) лицензия BSD-2-Clause. Лицензии остальных зависимостей приведены в [уведомлениях](THIRD_PARTY_NOTICES).
