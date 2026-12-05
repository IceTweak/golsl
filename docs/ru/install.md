# Установка

Нужны Go 1.26.0 или новее с актуальными исправлениями безопасности и нативный C-компилятор. Выполняйте команды из корня копии [IceTweak/golsl](https://github.com/IceTweak/golsl). Скрипт `scripts/go.sh` включает cgo и помещает кэши Go и временные файлы сборки в `.deps/`.

## macOS

На arm64 или x86-64 при необходимости установите Xcode Command Line Tools командой `xcode-select --install`.

```sh
./scripts/bootstrap-liblsl.sh
mkdir -p bin
./scripts/go.sh build -o bin/golsl ./cmd/golsl
```

Скрипт сверяет SHA-256 официального пакета liblsl 1.17.7 и извлекает универсальный framework в `.deps/lsl.framework` без системной установки. Для автономной сборки передайте путь к `liblsl-1.17-Darwin-universal.pkg` первым аргументом. В бинарный файл записывается путь поиска framework из каталога сборки. Сохраните framework на этом месте.

## Linux

Скрипт поддерживает Linux с glibc на x86-64 и arm64. Нужны C-компилятор, curl и стандартные средства работы с архивами. Для Ubuntu 24.04 выполните `sudo apt-get install build-essential curl ca-certificates`.

```sh
./scripts/bootstrap-liblsl.sh
mkdir -p bin
./scripts/go.sh build -o bin/golsl ./cmd/golsl
```

Тот же скрипт проверяет и распаковывает подходящий архив liblsl 1.17.7 в `.deps/liblsl`. Для автономной сборки передайте архив `liblsl-1.17.7-jammy_amd64.tar.gz` или `liblsl-1.17.7-jammy_arm64.tar.gz` нужной архитектуры из [релиза liblsl](https://github.com/sccn/liblsl/releases/tag/v1.17.7). Скрипт `scripts/go.sh` автоматически задаёт пути к локальным заголовкам, динамической библиотеке и каталогам её поиска при запуске.

Если совместимая системная liblsl уже установлена вместе с заголовками и динамической библиотекой, пропустите bootstrap. Для установки с другим префиксом задайте `CGO_CFLAGS="-I/prefix/include"` и `CGO_LDFLAGS="-L/prefix/lib -Wl,-rpath,/prefix/lib"`. Команда `ldd bin/golsl` показывает путь к библиотеке. Go, C-компилятор и liblsl должны использовать одну целевую архитектуру.

Далее — [быстрый запуск](quickstart.md).
