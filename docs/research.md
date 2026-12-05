# Экосистема Lab Streaming Layer

## Потоки и метаданные

LSL передаёт именованные потоки измерений и событий между приложениями. `liblsl` реализует обнаружение и доставку данных, а также измерение расхождения часов. Outlet объявляет поток. Inlet подключается к обнаруженному потоку и получает данные, исходные метки времени и XML-метаданные. `source_id` задаёт приложение-источник, а `uid` идентифицирует отдельный экземпляр outlet. [Документация LSL](https://labstreaminglayer.readthedocs.io/info/intro.html)

`golsl` использует официальный C API liblsl 1.17.7 через cgo. Обнаружение возвращает краткие сведения о потоке. Чтобы прочитать секцию `desc` с названием и единицей измерения каждого канала, адаптер получает полное описание через открытый inlet. Формат выборки на границе Go — `float64` с преобразованием числового формата liblsl. [C API v1.17.7](https://github.com/sccn/liblsl/tree/v1.17.7/include) · [Релиз v1.17.7](https://github.com/sccn/liblsl/releases/tag/v1.17.7)

## Сетевой транспорт LSL

Outlet и inlet взаимодействуют напрямую по схеме peer-to-peer, без брокера MQTT или Kafka. Для обнаружения потоков LSL использует UDP (multicast, broadcast или unicast). Отсчёты передаются по TCP, а смещение часов измеряется отдельными UDP-запросами. [Устройство liblsl](https://labstreaminglayer.readthedocs.io/projects/liblsl/internals/overview.html) · [Синхронизация времени](https://labstreaminglayer.readthedocs.io/info/time_synchronization.html)

Порт обнаружения по умолчанию — UDP 16571. Обычный диапазон служебных портов TCP и UDP — 16572–16603. Порт обнаружения и диапазон настраиваются в liblsl. LSL передаёт данные без шифрования, поэтому используйте доверенную локальную сеть или VPN. HTTP-сервер `golsl` по умолчанию слушает только loopback (`127.0.0.1:8080`). Этот адрес относится к HTTP-серверу и не ограничивает сетевой обмен LSL. [Сетевые настройки LSL](https://labstreaminglayer.readthedocs.io/info/network-connectivity.html)

## Python, запись и XDF

- `pylsl` предоставляет Python-интерфейс к liblsl. Python-скрипт может публиковать свой outlet для `golsl bridge` или принимать синтетический поток команды `golsl sim`. [pylsl](https://github.com/labstreaminglayer/pylsl)
- LabRecorder обнаруживает LSL-потоки и записывает выбранные источники в XDF. Его можно подключить к тому же outlet параллельно с мостом. [LabRecorder](https://github.com/labstreaminglayer/App-LabRecorder)
- XDF хранит несколько потоков, XML-заголовки, отсчёты с метками времени и измерения смещения часов. `golsl` отдаёт окно для оперативного просмотра. Для долговременной записи используйте LabRecorder. [Спецификация XDF](https://github.com/sccn/xdf/wiki/Specifications)
- Монотонные часы LSL имеют произвольное начало отсчёта. LSL оценивает поправку между часами источника и приёмника. Она нужна, если вы совмещаете данные от нескольких часов на одной шкале. [Синхронизация времени LSL](https://labstreaminglayer.readthedocs.io/info/time_synchronization.html)

## Приложения устройств

- OpenBCI GUI через виджет Networking может публиковать потоки LSL для потребителей в локальной сети. [Руководство OpenBCI по LSL](https://docs.openbci.com/Software/CompatibleThirdPartySoftware/LSL/)
- LSL-BrainVisionRDA публикует в LSL данные, полученные через интерфейс Remote Data Access (RDA) BrainVision Recorder. [Репозиторий Brain Products](https://github.com/brain-products/LSL-BrainVisionRDA)
- Названия потоков, `source_id`, наборы каналов и единицы измерения задаёт приложение-источник. Список поддерживаемых устройств и приложений опубликован в каталоге LSL. Проверки в этом проекте выполнялись на синтетическом outlet. [Каталог устройств LSL](https://labstreaminglayer.readthedocs.io/info/supported_devices.html)
