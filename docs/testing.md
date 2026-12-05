# Журнал проверки

Проверки выполнены 6 декабря 2026 года на macOS arm64 с Go 1.27.0. Кэш, временные файлы и liblsl размещены в `.deps`.

## RED → GREEN

| Сценарий | RED | GREEN |
|---|---|---|
| Хронология и переполнение кольца | `test ./internal/window` — `undefined New` | Тесты кольца прошли |
| Истечение временного окна | Два отсчёта вместо одного | Тест прошёл |
| Невалидный отсчёт | Принят пустой отсчёт | Тест прошёл |
| Статистика окна | `test ./internal/metrics` — `undefined Compute` | Проверены вручную рассчитанные mean, RMS, std, min, max и rate |
| Воспроизводимый EEG | `test ./internal/sim` — `undefined Default/New` | Проверены воспроизводимость, проекция на 10/20 Гц и границы конфигурации |
| WebSocket | `undefined New/Config`. Первая попытка TCP в исходном окружении не смогла открыть порт | В текущем окружении прошли тесты транспорта и реального TCP |
| Разбор XML | `test ./internal/stream` — `undefined ParseInfo` | Сохранены идентификатор, название и единица канала, признак синтетики |
| Обмен через C API | `test -tags integration ./internal/stream` — отсутствовали `NewOutlet`, `Selector` и `Connect` | Нативные UDP discovery, TCP outlet/inlet, float64 и отмена прошли |
| Метрики и осциллограммы | `test ./internal/bridge` — `undefined newFrame` | Метрики учитывают все 500 отсчётов, кадр сохраняет края окна |
| Встроенная панель | `test ./internal/web` — HTTP 404 на HTML, CSS и JS | Все три маршрута отдали нужное содержимое |
| Параметры запуска | `test ./cmd/golsl` — `undefined parseConfig` | Проверены настройки по умолчанию и валидация селектора |
| Проверка WebSocket-кадра | `test ./cmd/smoke` — `undefined checkFrame` | Валидный кадр принят, бесконечный RMS отклонён |

## Сборка и проверки

```sh
./scripts/bootstrap-liblsl.sh /Users/icetweak/.hermes/cache/scratch/golsl-liblsl-1.17.7.pkg
./scripts/bootstrap-liblsl.sh
lipo -archs .deps/lsl.framework/Versions/A/lsl
./scripts/go.sh test -race -shuffle=on -count=1 ./...
./scripts/go.sh vet ./...
./scripts/go.sh vet -tags integration ./...
./scripts/go.sh test -race -tags integration -count=1 -v ./internal/stream
./scripts/go.sh build -o bin/golsl ./cmd/golsl
./scripts/go.sh build -o bin/smoke ./cmd/smoke
otool -L bin/golsl
```

SHA-256 локального пакета совпал. Bootstrap успешно извлёк framework из пакета, повторный запуск использовал готовый framework. `lipo` показал `x86_64 arm64`. `otool` подтвердил привязку к `@rpath/lsl.framework/Versions/A/lsl` версии 1.17.7. Все восемь пакетов прошли race-тесты. Оба запуска `vet` завершились с кодом 0. Интеграционный тест проверил выбор по `source_id` и паре имя/тип, имя с обоими видами кавычек, отказ при дубликатах, метаданные, точное совпадение float64 и метки времени, конечную поправку часов и отмену чтения. Тест отмены обнаружения завершился примерно за 0,60 с.

## Сквозная проверка

```sh
./bin/smoke -demo ./bin/golsl
# В отдельном терминале запущен ./bin/golsl без аргументов
curl -fsS --max-time 3 http://127.0.0.1:8080/healthz
./bin/smoke -url http://127.0.0.1:8080
```

Управляемый demo выдал 17 кадров, 8 каналов, 500 отсчётов в полном окне и 250,00 Гц. После вытеснения старых отсчётов старейшая метка сдвинулась на 0,052 с. Demo завершился с кодом 0 по SIGINT. Второй запуск открыл `127.0.0.1:8080`, вернул `{"status":"ok"}` и прошёл smoke за 15 кадров. Завершение по SIGTERM также вернуло код 0.

Отдельные процессы проверены с такими командами. Для каждого моста smoke использовал адрес, напечатанный в строке `listening`.

```sh
./bin/golsl sim -source-id golsl-split-final -name 'golsl split EEG'
./bin/golsl bridge -source-id golsl-split-final -listen 127.0.0.1:0
./bin/golsl bridge -name 'golsl split EEG' -type EEG -listen 127.0.0.1:0
./bin/smoke -url "$address"
```

При выборе по идентификатору smoke получил 16 кадров, 501 отсчёт и 250,00 Гц. При выборе по имени и типу получено 15 кадров, 500 отсчётов и 249,95 Гц. Каждый мост остановлен по SIGTERM до остановки симулятора. Все три процесса завершились с кодом 0. При предыдущей одновременной остановке outlet успел закрыться первым. Мост сообщил о потере источника и вернул код 1.

## Панель

`node --check internal/web/static/dashboard.js` прошёл. Команда `node .deps/visual-check/check.mjs` открыла реальный demo в установленном Chrome через DevTools Protocol. На 1280×1000 и 390×844 отрисованы восемь осциллограмм и восемь строк статистики. Canvas сохранил тот же DOM-узел при изменении метрик. Горизонтальной прокрутки страницы нет, широкая таблица прокручивается внутри своего блока. После SIGINT статус изменился на `Reconnecting`. Исключений JavaScript не было. Снимки сохранены в `.deps/visual-check/desktop.png` и `.deps/visual-check/mobile.png`.

Проверки Linux, macOS x86_64 и аппаратного источника в этот прогон не входили.

## Независимая проверка

- `./scripts/go.sh test -count=1 -race ./...` — все восемь пакетов вывели `ok`.
- `./scripts/go.sh vet ./...` — код выхода 0.
- `./scripts/go.sh test -count=1 -race -tags integration -v ./internal/stream` — `PASS`. Обмен outlet/inlet занял 3,75 с, тест отмены обнаружения — 0,60 с.
- `./bin/smoke -demo ./bin/golsl` — `WebSocket OK: 17 frames, 8 channels, 501 samples, 250.00 Hz, rollover 0.048s` и `Demo exited cleanly after SIGINT`.
- При офлайн-установке liblsl через bootstrap контрольная сумма SHA-256 совпала.
- Повторный запуск `./scripts/go.sh test -race -shuffle=on -count=1 ./...` — `PASS`.

Независимые проверки охватили только macOS arm64 и синтетические источники.
