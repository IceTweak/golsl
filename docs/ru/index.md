# golsl

golsl — монитор числовых потоков [Lab Streaming Layer](https://labstreaminglayer.readthedocs.io/info/intro.html) (LSL) на Go. Программа обнаруживает один outlet через нативную liblsl, хранит ограниченное скользящее окно и показывает осциллограммы и статистику каналов в локальном браузере. Для разработки и проверки тракта симулятор публикует синтетический ЭЭГ-сигнал в микровольтах.

Начните с [установки](install.md) и [быстрого запуска](quickstart.md). Для работы с LSL из своего приложения используйте [Go API](api.md). Для непрерывной записи подключите [LabRecorder](https://github.com/labstreaminglayer/App-LabRecorder) к тому же outlet и сохраняйте данные в XDF. golsl предназначен для разработки и просмотра потоков. Клиническая диагностика выходит за рамки проекта.

```{toctree}
:maxdepth: 1

install
quickstart
configuration
bci-pipeline
architecture
api
protocol
operations
contributing
```
