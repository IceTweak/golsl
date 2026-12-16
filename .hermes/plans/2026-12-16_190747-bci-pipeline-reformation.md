# Реформация golsl в EEG/BCI-конвейер — Implementation Plan

> **For Hermes:** Use subagent-driven-development skill to implement this plan task-by-task.
> Реализацию и проектирование делегировать локальному Codex CLI; Hermes проверяет соответствие требованиям и результаты. Текущая задача — только планирование, без реализации, коммитов и публикации.

**Goal:** Поэтапно превратить текущий LSL-монитор в ограниченный по памяти EEG-конвейер с чанками, окнами, спектральными признаками и независимыми выходами, сохранив текущий API и монитор.

**Architecture:** Сохранить `pkg/lsl` как транспорт, выделить вычислительное ядро без зависимости от cgo и отделить acquisition от UI. Начать с линейной последовательности обработки, не с универсального DAG.

**Tech Stack:** Go с минимумом из `go.mod`, существующие liblsl/cgo и Gorilla WebSocket; Gonum FFT — предлагаемая зависимость, версия проверяется и фиксируется отдельно при реализации.

---

## 1. Статус и ограничения

- **Status: только план; проверки реализации НЕ выполнены.** Все команды ниже предназначены для будущей реализации.
- Hermes перепроверил исходное состояние: ветка `chore/prepare-v0.1.0`, commit `e2caa1d`; до создания плана рабочее дерево было чистым.
- В этой задаче разрешено изменение только `.hermes/plans/2026-12-16_190747-bci-pipeline-reformation.md`.
- Код, зависимости, CI и документация прочитаны как источники проектирования; сборки, установки и публикация не выполнялись.
- Все новые пути, типы, интерфейсы, флаги, команды и тесты в разделах предложения являются **предлагаемыми**, а не существующими возможностями.
- Обязательная шапка сохранена; её указания об исполнителях относятся к будущей реализации, не запускают её сейчас.
- Не читать credentials; не включать исходные EEG и идентифицирующие метаданные в публичные артефакты.
- Не обещать hard real-time, отсутствие GC, клиническую пригодность или качество на аппаратном EEG по синтетике.

## 2. Аудит текущего состояния

| Точный текущий путь | Наблюдение и следствие для проекта |
| --- | --- |
| `go.mod` | Модуль `github.com/IceTweak/golsl`, минимум Go `1.26.0`; Gorilla `v1.5.4-0.20240701034025-d67f41855da4`, косвенный `x/net v0.63.0`; Gonum отсутствует. |
| `cmd/golsl/config.go` | Только `demo/sim/bridge`, default `demo`; окно UI 2s, discovery 10s, loopback HTTP; сохранить старый parsing и exit codes. |
| `cmd/golsl/main.go` | Симулятор публикуется в настоящий outlet; bridge подключается к inlet; HTTP, producer и bridge координируются context и ожиданием workers. |
| `internal/sim/sim.go` | Детерминированные значения EEG в µV; default 8 каналов, 250 Hz, seed 42; 10 Hz, опционально 20 Hz и шум. |
| `cmd/golsl/main.go` | Сигнал считается по индексу, timestamps ставятся через LocalClock на ticker; задержанный ticker может пропускать ticks. Это не эталон равномерных часов. |
| `pkg/lsl/native.go` | cgo, LocalClock, Selector, NativeError, ErrClosed/ErrAmbiguous; discovery разрешает максимум два совпадения для выявления неоднозначности. |
| `pkg/lsl/inlet.go` | Numeric-only, 1–256 каналов; native buffer 4096 samples, recovery выключен; Pull возвращает raw timestamp, TimeCorrection — отдельный offset. |
| `pkg/lsl/inlet.go` | Native waits до 150ms, discovery до 600ms; mutex сериализует calls. Cancel не прерывает C-вызов мгновенно. |
| `pkg/lsl/outlet.go` | Float64 sample Push; положительный конечный timestamp; явное владение handle и idempotent Close; numeric channel metadata. |
| `pkg/lsl/info.go` | Info содержит Name/Type/SourceID/UID, nominal rate, channel label/unit/type и Synthetic; отсутствующие labels заполняются CHn. |
| `internal/bridge/bridge.go` | Pull → Ring.Append → snapshot/statistics → JSON → Publish в одном цикле; не более 8 UI snapshots/s при поступлении samples. |
| `internal/window/ring.go` | Кольцо UI по времени; копирует values при Append и Snapshot; допускает равные timestamps; это не N/H DSP window. |
| `internal/bridge/frame.go` | Метрики по полному retained window, preview максимум min(N,129,floor(12000/C)+1), выбор по индексам, не антиалиасинг. |
| `internal/metrics/metrics.go` | Mean/RMS/population std/min/max/peak-to-peak, source-scale estimated rate; FFT и bandpower отсутствуют. |
| `internal/web/server.go` | `/healthz` = HTTP 200 и `{"status":"ok"}`; `/ws` — JSON snapshots; slow client отключается при полном queue или write timeout. |
| `internal/web/dashboard.go`, `internal/web/static/dashboard.js` | Старый dashboard потребляет waveform/statistics; не представлять его EEG decoder UI. |
| `cmd/smoke/main.go`, `cmd/smoke/check.go`, `cmd/smoke/process.go` | Существующий smoke проверяет demo/WebSocket и завершение; сохранить отдельным regression gate. |
| `pkg/lsl/native_integration_test.go`, `pkg/lsl/lifetime_test.go` | Существующие native round-trip и lifetime contracts — основа регрессии, не доказательство новых features. |
| `scripts/bootstrap-liblsl.sh` | Закрепляет liblsl 1.17.7, архивы и SHA256; macOS framework и Linux shared library. |
| `scripts/go.sh` | Принудительно `CGO_ENABLED=1`; непригоден для доказательства native-free core. |
| `.github/workflows/ci.yml` | Native matrix ubuntu-24.04/macos-15 × minimum/stable Go; race/integration/vet/demo smoke; отдельные vendor и workflow gates. |
| `.github/workflows/codeql.yml`, `.github/workflows/govulncheck.yml` | CodeQL Go/actions и govulncheck с integration; сохранить security coverage. |
| `.github/workflows/dependency-review.yml` | Severity low, scopes unknown/runtime/development; новую FFT dependency пропустить через этот gate без ослабления. |
| `.github/workflows/docs.yml`, `docs/build.py` | Strict build всех локалей; поддерживать en/ru/zh_CN одновременно. |
| `.github/workflows/release.yml`, `docs/releases/runbook.md` | Release policy, maintenance branch, notes и CI/docs/security до source publication. |
| `docs/releases/v0.1.0.md` | Явный draft первоначального source release; наличие файла не доказывает публикацию 0.1.0. |
| `README.md`, `README.ru.md`, `README.zh-CN.md` | Сегодня продукт — numeric LSL monitor; описание изменять только после появления проверенного pipeline. |
| `docs/en/architecture.md`, `docs/en/api.md`, `docs/en/protocol.md`, `docs/en/configuration.md`, `docs/en/operations.md` | Фиксируют clocks, limits, lifetime, старые payload/CLI и HTTP-only health. |
| `docs/ru/architecture.md`, `docs/zh_CN/architecture.md` | Локализованные архитектурные страницы должны обновляться синхронно с английской. |
| `docs/testing.md` | Архивный отчёт прошлых прогонов, включая obsolete `internal/stream`; не заменять его новыми результатами и не переносить PASS на новый core. |

## 3. Цели, non-goals и граница MVP

- Цель: один numeric EEG source, bounded acquisition, contiguous windows, absolute alpha/beta power и отдельный numeric LSL outlet.
- Первая вертикаль: синтетика → **реальный LSL transport** → Chunk → окна → bandpower → numeric LSL outlet → проверочный inlet.
- В этой вертикали **нет фильтров**; detrend mean внутри спектрального estimator не является онлайн notch/bandpass stage.
- Полный MVP = первая вертикаль плюс ownership/backpressure, clocks/discontinuities, CLI opt-in, диагностика, compatibility и CI/docs/evidence gates.
- Старый монитор остаётся доступным; новый pipeline предлагается отдельным режимом `pipeline`, default CLI остаётся `demo`.
- MVP завершается только после реального e2e и старого UI smoke, а не после unit FFT tests или mock sink.
- Следующая итерация: causal notch/bandpass, проверенный warmup и phase response; затем UI features по отдельному протоколу.
- Отложено: string markers/events, decoder/training, ONNX/inference, DAG/plugins, Serial/BLE, XDF/EDF, recorder и гарантированная запись без потерь.
- Нет multisource synchronization, автоматического resampling, артефакт-коррекции и автоматической интерпретации неизвестных units.
- SourceID не является аутентификацией; сетевые ограничения и origin checks старого сервера сохраняются.

## 4. Предлагаемое дерево и границы

Все пути в этом дереве **предлагаемые**, кроме явно помеченных текущими; существующие файлы не переименовывать ради структуры.

```text
internal/bci/                 # предлагаемый cgo-free core
  chunk.go, metadata.go       # dense data и immutable identity
  pool.go, errors.go         # bounded ownership и причины отказов
  clock.go, continuity.go    # clock records и segment policy без native calls
  window.go                  # N/H ring, full-window readiness
  processor.go, runner.go    # последовательный execution и cancellation
  diagnostics.go             # bounded counters/histograms
internal/dsp/                # предлагаемый cgo-free numeric core
  spectrum.go, bands.go      # FFT PSD и band integration
  filter.go                  # только после MVP
internal/adapters/lslsource/  # предлагаемый native boundary: source.go, clock.go
internal/adapters/lslsink/    # предлагаемый native boundary: sink.go, metadata.go
internal/adapters/legacyui/   # предлагаемый optional compatibility sink: sink.go
internal/bci/testdata/        # предлагаемые компактные fixtures и provenance.md
cmd/golsl/pipeline.go         # предлагаемый opt-in composition root
cmd/smoke/features.go         # предлагаемый настоящий feature outlet/inlet smoke
pkg/lsl/                     # текущий публичный транспорт, additive-only
internal/bridge/              # текущий legacy monitor, сохраняется
internal/window/              # текущее UI ring; не смешивать с bci/window.go
internal/metrics/             # текущая UI statistics, не telemetry pipeline
```

Предлагаемые контракты ниже — проектные описания, не код и не опубликованный API.
- Source: единственный acquisition owner, читает в выданный writable Chunk; возвращает count/status/error и immutable metadata перед началом session.
- Chunk: транспортный batch отсчётов с timestamps; не окно и не контейнер features.
- Processor: синхронно получает mutable данные своего runner, сохраняет state между chunks; Reset(reason) обязателен для stateful stage.
- Window builder: копирует нужные данные в свой ring, выдаёт полное окно N через H новых samples; downstream borrow действует до возврата.
- Feature extractor: синхронно читает окно и создаёт компактный immutable FeatureFrame; не выполняет I/O.
- Sink: получает собственную копию compact frame, работает в отдельном bounded worker; сообщает failure supervisor.
- Runner: acquisition worker + один последовательный DSP/window/features worker + независимые sink workers; горутина на узел не требуется.
- Core не импортирует `pkg/lsl`, `internal/web`, cgo или native adapters; context/time допустимы, LSL clock получается через adapter.
- Публичный `pkg/bci` сейчас не создавать: выход к API только после второго независимого потребителя core и отдельного ADR по стабильности.

## 5. ADR: выбранные defaults и альтернативы

| ADR | Предлагаемый default | Альтернатива и причина отклонения в MVP |
| --- | --- | --- |
| A1: execution | Линейный synchronous compute runner | DAG/channels на stage усложняют ordering, ownership и shutdown. |
| A2: dense layout | Sample-major interleaved float64 | Channel-major удобнее FFT, но native numeric samples и acquisition проще без transpose; FFT scratch собирается по каналу. |
| A3: ownership | Fixed pool + transfer ownership, compact copies для sinks | Refcount/shared raw buffers требуют сложного lifetime; вводить только по профилю. |
| A4: overload | Основная обработка fail-fast | Silent drop создаёт правдоподобные, но неверные spectra; unbounded buffering запрещён. |
| A5: FFT | Gonum candidate за internal abstraction | Собственный production FFT увеличивает риск; простой DFT допустим только как независимый test oracle. |
| A6: windows | N=500, H=125 при Fs=250 Hz | Adaptive/time-only windows дают неопределённую частотную сетку; default соответствует 2s/0.5s. |
| A7: clocks | Raw хранится, explicit mapping один раз на feature publication | Automatic LSL processing скрывает коррекцию и создаёт риск double correction. |
| A8: UI | Старый disconnect-on-overflow сохраняется | Latest-wins допустим только в новом opt-in feature UI с явной loss semantics. |
| A9: native chunks | Сначала сборка Chunk через sample Pull | Native chunk API добавлять только после benchmark и проверки 1.17.7 headers. |
| A10: packaging | Internal cgo-free core | Ранний публичный framework фиксирует неподтверждённые интерфейсы. |

### 5.1. Chunk, identity, units и память

- Единственный layout: `values[sampleIndex*C+channelIndex]`, float64, C постоянно в segment; timestamps — отдельный float64 массив.
- Вместимость B samples, valid count M: `0 < M <= B`, длина valid values = M*C, raw timestamps = M; хвост capacity не читать.
- Default B=25 при 250Hz, flush deadline 100ms от первого sample; partial chunks не дополнять нулями и не терять.
- При cancel обработать уже переданные chunks до согласованной bounded shutdown policy; незавершённый acquisition chunk вернуть pool и посчитать discarded samples.
- EOF/штатный stop может flush partial; ошибка/discontinuity закрывает старый segment, не объединять samples по обе стороны разрыва.
- Chunk содержит SessionID, SegmentID, ChunkSequence, FirstSampleIndex, count и ссылку на immutable metadata.
- SessionID новый при старте pipeline; SegmentID растёт при reconnect/reset/gap; ChunkSequence монотонен в session и не переиспользуется.
- FirstSampleIndex — индекс принятых отсчётов в segment, не доказательство отсутствия потерь upstream; source без sequence не позволяет знать точное число потерянных samples.
- Identity включает source_id, uid, name, type, synthetic, nominal rate, ordered channel descriptors, config/schema version и clock domain.
- Изменение UID/rate/channel count/order/unit означает новый segment и повторную валидацию; несовместимая конфигурация завершает MVP.
- Сохранять labels даже при дубликатах, различать index; metadata ограничить размерами, копировать при connect и не менять в workers.
- Входные units сохранять; для MVP принимать явные V/mV/µV/uV, приводить вычисления к µV известным коэффициентом и сохранять исходный unit/scale.
- Пустой/неизвестный unit отклонять для physical bandpower, разрешать только через явный unit override в конфигурации с provenance.
- UI legacy продолжает source units; normalize только отдельную compute копию, не менять старые waveform/statistics.
- Pool: заранее K=8 slots по B*C values и B timestamps; ограничить C<=256, проверять произведения/bytes до allocation.
- `sync.Pool` не использовать как bounded allocator: GC может удалить элементы; выделение сверх K на exhaustion запрещено.
- Ownership: free → acquisition writable → queue transfer → runner sole owner → release ровно один раз после копирования в ring.
- На ошибке enqueue ownership остаётся acquisition; на cancel supervisor возвращает все queue slots, после join проверяет outstanding=0.
- Raw Chunk не отдавать sinks; legacy UI adapter получает bounded копию raw samples до нормализации, feature sinks — компактные immutable copies.
- Fan-out не требует refcount: один независимый bounded buffer на sink; shared immutable JSON допустим только без pooled reuse до конца всех readers.
- Память бюджетировать как K*B*(C+1)*8 + N*(C+1)*8 + FFT scratch + суммы sink queues/metadata/UI copies; включить native inlet и socket buffers отдельно.

### 5.2. Backpressure, loss и lifecycle

- Невозможно одновременно гарантировать lossless, bounded memory и поддержку бесконечно медленного sink; policy обязана выбрать отказ или потери.
- Acquisition queue и pool bounded; отсутствие свободного slot или полная compute queue означает typed overload и остановку MVP с exit 1.
- Не блокировать acquisition бесконечно, не удалять oldest chunks, не продолжать spectra после неучтённой потери.
- Numeric feature sink является required: очередь full, publish error или зависший worker приводят к fail-fast всего pipeline.
- UI optional: медленный клиент не тормозит numeric sink; старый `/ws` сохраняет disconnect, новый latest-wins обязан считать discarded frames.
- LSL Push не гарантирует потребление downstream inlet; успешная публикация не равна lossless delivery/recording.
- Native inlet 4096 и upstream buffers могут потерять данные до приложения; диагностировать timestamp gaps, не обещать точный source loss count.
- Discontinuity: regression, duplicate timestamp для DSP, чрезмерный gap, stale/jumping clock offset, metadata change, reconnect, invalid sample.
- Gap завершает segment: очистить ring/processor state, увеличить SegmentID, начать warmup; invalid shape/NaN/Inf и overload в MVP фатальны.
- MVP не reconnect автоматически после lost source: stop и restart создают новую session; дальнейший reconnect требует отдельного тестируемого policy.
- Supervisor хранит первую причину, отменяет workers, закрывает source/sinks, join всех workers, возвращает slots; закрывать queues только их owner.
- Отдельные deadlines: discovery 10s, correction acquisition 2s, partial flush 100ms, graceful shutdown target 3s; это предлагаемые настройки.
- Native blocking Push не имеет context API: перед реализацией проверить bounded поведение liblsl; не маскировать зависший C-call утечкой новой goroutine на каждый timeout.
- Если native call нельзя ограничить, отразить ограничение shutdown и применить внешний process watchdog в e2e; не заявлять строгий deadline.

### 5.3. Окна, irregular input и clocks

- N = durationSeconds*Fs, H = hopSeconds*Fs; требовать finite positive Fs, N>=4, 1<=H<=N и upper memory limits.
- Секунды принимать только если произведение отличается от ближайшего целого не более 1e-9 sample; не округлять молча нецелую конфигурацию.
- Default 2s/0.5s при 250Hz даёт N=500/H=125; для другого Fs выполнить ту же проверку, Nyquist должен покрывать beta до 30Hz.
- Window count: первое после N contiguous samples, затем каждые H; chunk boundaries не влияют на окно и его результат.
- Timestamp окна = timestamp последнего реального sample, начало = первого; coverage `(N-1)/Fs`, а N/Fs — длительность конфигурации FFT.
- Warmup: не публиковать features до полного N; неполное последнее окно не zero-pad, считать incomplete window при остановке.
- Raw timestamps остаются per-sample, не заменяются синтетической сеткой; FFT использует nominal Fs лишь после проверки равномерности.
- Предлагаемый jitter tolerance для regular входа: отклонение каждого dt от 1/Fs <=25%; сделать явной настройкой и проверить на реальных источниках до ослабления.
- dt<=0 или dt>1.5/Fs — discontinuity; промежуточное нарушение tolerance также reset с отдельной причиной; никаких скрытых interpolation/drop/resample.
- Fs=0 отклоняется в feature mode; старый bridge по-прежнему принимает irregular stream и использует 250Hz только для sizing UI ring.
- Старый ticker sim может нарушать jitter policy; для e2e использовать test publisher с sample-index timestamps и paced batches, отдельно проверить legacy sim под scheduling jitter.
- Overlap 75% создаёт коррелированные features: четыре features/s не являются четырьмя независимыми наблюдениями/s; измерять lag correlation отдельно от throughput.
- Clock record хранит raw source domain, measured offset seconds, correction measurement local time, offset age и mapping generation.
- Adapter явно оставляет автоматический timestamp postprocessing выключенным; feature outlet timestamp = raw window-end + offset snapshot ровно один раз.
- Новый outlet живёт в local LSL domain; его consumer вправе делать свою correction для следующего clock domain, не повторять исходный offset.
- Получать initial correction до публикации, refresh каждые 5s; age>15s или jump>5ms — предлагаемые пороги, configurable и отражены в diagnostics.
- При устаревании mapping не публиковать misleading features: reset segment и попытаться получить mapping в deadline, failure завершает MVP.
- Offset jump закрывает segment; одно окно не должно пересекать mapping generation. Не применять свежий offset задним числом к уже опубликованным frames.
- Для локального synthetic source offset не предполагать нулём: пройти тот же измеряемый путь, проверить raw/mapped значения.
- Processing latency измерять monotonic Go duration от acquisition receipt/window-ready до feature enqueue/publish; это не source-to-local clock разность.
- Source age = local LSL now - mapped window-end — отдельная метрика с неопределённостью offset; timeouts не выводить из signal timestamps.

### 5.4. FFT, PSD и bandpower

- Каждое полное окно/канал: удалить арифметическое mean, затем periodic Hann `w[n]=0.5-0.5*cos(2πn/N)`, n=0…N-1.
- Не использовать symmetric Hann с N-1 в знаменателе без изменения schema/config version и golden fixtures.
- DFT convention: forward ненормированный; для библиотеки отдельно проверить sign/scale и bins odd/even N.
- Двусторонняя density = |FFT(x*w)[k]|² / (Fs*sum(w²)); односторонняя удваивает только внутренние positive bins.
- DC не удваивать; Nyquist при чётном N не удваивать; при нечётном N последний bin удваивается, отдельного Nyquist bin нет.
- Δf=Fs/N; PSD имеет µV²/Hz, absolute power = сумма PSD[k]*Δf и имеет µV²; не делить bandpower ещё раз на ширину полосы.
- Alpha [8,13), beta [13,30): включать bins по их центрам, 13Hz принадлежит только beta, 30Hz исключается; fractional edge weighting в MVP нет.
- Эта дискретная quadrature policy фиксируется в metadata; для N/Fs, не совмещающих границы с bins, результат зависит от сетки явно.
- Контроль Parseval: сумма one-sided PSD*Δf равна sum((detrended*xWindow)²)/sum(w²), а не обязательно исходной variance каждого finite signal.
- Constant/DC после detrend даёт нулевой spectrum; zero input даёт нулевые powers без NaN, alpha/beta ratio не входит в MVP.
- NaN/Inf входа или overflow вычислений — typed invalid-data error, без публикации частичного frame; clipping и silent replacement запрещены.
- Golden tests: zero/DC; bin-centered sine 10Hz, 20Hz с аналитической A²/2; сумма тонов; граничные 8/13/30Hz; odd/even N и Nyquist.
- Для Nyquist oracle учитывать Hann и detrend: сравнивать с независимым O(N²) DFT, а не безусловно A²/2 для любого окна/частоты.
- Fixture expected values считать независимым Go test oracle либо вручную вывести; provenance с формулой/precision/tolerance, Python runtime не нужен.
- Начальная numerical tolerance 1e-9 relative плюс 1e-12 absolute для небольших fixtures — предлагаемый критерий, подтвердить conditioning.
- Gonum остаётся proposed dependency: при реализации выбрать конкретную версию, проверить license, Go minimum, advisory database, vendor diff и transitive graph.

### 5.5. Feature output и совместимость

- Предлагаемый FeatureFrame: schema version, session/segment/window sequence, channel identity, window start/end raw, mapped end, clock generation/age, config digest, powers и validity.
- Numeric outlet: Type `BCIFeatures`, ordered labels `<label>:alpha_power`, `<label>:beta_power`, units µV², nominal rate Fs/H.
- Это транспорт только powers и mapped window-end: полный FeatureFrame, per-frame SegmentID/sequence, raw start/end и clock age не помещаются автоматически в числовые samples. В MVP они проверяются на внутреннем контракте и сохраняются в bounded diagnostics/evidence; не заявлять передачу этих полей через outlet. Session/config/schema описываются в статических XML-метаданных; отдельный событийный канал отложен.
- SourceID feature outlet отдельный от входа, стабильный для заданной конфигурации; UID назначается liblsl; session/provenance описываются в outlet metadata.
- Порядок values фиксировать channel-major pairs alpha/beta; не путать его с sample-major raw Chunk; schema описывает оба порядка.
- Ограничение текущего wrapper: 2*C feature channels должно быть <=256; MVP feature mode поддерживает до 128 входных каналов, legacy остаётся до 256.
- Session metadata и конфигурацию добавить additive способом в XML feature outlet; не подменять исходный Info и не притворяться EEG outlet.
- Публичные `Connect`, `Pull`, `Push`, `TimeCorrection`, `Info`, ошибки и lifetime сохраняются; существующий sample API остаётся рабочим даже при добавлении chunks.
- `demo/sim/bridge` и их flags/defaults/exit codes не меняются; включение features исключительно через новый opt-in `pipeline`.
- `/ws` сохраняет schema, source timestamps, source units, UI window semantics, 8Hz cap и disconnect policy; не добавлять PSD вместо старых metrics.
- `/healthz` сохраняет HTTP-only liveness и прежний JSON; proposed `/readyz` отдельно может показывать warmup/running/failed без изменения старого endpoint.
- Feature UI отложен; будущий `/ws/v2/features` должен иметь versioned schema и явные latest-wins/loss counters, старый `/ws` не удалять.
- При optional UI в pipeline legacy adapter использует исходные samples и отдельное старое кольцо; computational window не заменяет time-based UI ring.

## 6. Последовательные задачи и небольшие PR

Все Create/Modify/Test и команды ниже **предлагаемые будущие действия**. RED выполняется до GREEN; успешные результаты сейчас не заявляются.
Для каждой задачи сохранять фактические команды, exit status, окружение и ограничения в новом evidence report из задачи 9.

### Задача 1 / PR 1: cgo-free контракты, bounded Chunk и ownership

- Цель: закрепить representation и память без изменения пользовательского поведения; dependencies: утверждённые ADR A1–A4/A10.
- Create: `internal/bci/chunk.go`, `internal/bci/metadata.go`, `internal/bci/pool.go`, `internal/bci/errors.go`.
- Modify: существующих production файлов нет; Test/Create: `internal/bci/chunk_test.go`, `internal/bci/pool_test.go`.
- [ ] RED: таблицы invalid shape/overflow/partial chunk/metadata mutation; exhaustion, double release, use-after-transfer обнаруживать в test harness.
- [ ] Будущая RED/GREEN проверка: `CGO_ENABLED=0 go test ./internal/bci -run 'TestChunk|TestPool' -count=1`.
- [ ] GREEN: bounded slots, explicit transfer/release, без native imports; при cancellation вернуть каждый slot.
- [ ] Будущая race проверка: `CGO_ENABLED=1 go test -race ./internal/bci -count=1`; race runtime требует cgo, но core не импортирует native adapter.
- Артефакт: private contracts и documented lifecycle; done: exhaustion не увеличивает slots, metadata immutable, outstanding=0 во всех error paths.

### Задача 2 / PR 2: contiguous окна и clock/discontinuity model

- Цель: N/H не зависят от chunk slicing; dependencies: задача 1.
- Create: `internal/bci/window.go`, `internal/bci/clock.go`, `internal/bci/continuity.go`.
- Modify: `internal/bci/metadata.go`; Test/Create: `internal/bci/window_test.go`, `internal/bci/clock_test.go`, `internal/bci/continuity_test.go`.
- [ ] RED: split одного сигнала на 1/7/25 samples даёт одинаковые окна; warmup N-1, hop H, partial final, fractional durations, invalid Fs.
- [ ] RED: duplicate/regression/gap/jitter, mapping jump/stale, no window across reset; raw timestamps не меняются.
- [ ] Будущая проверка: `CGO_ENABLED=0 go test ./internal/bci -run 'TestWindow|TestClock|TestContinuity' -count=1`.
- [ ] GREEN: full windows, segment reset и configurable thresholds; Fs=0 отклоняется, interpolation отсутствует.
- Артефакт: deterministic window engine; done: fixtures покрывают odd/even N, H=N/H=1, metadata changes и mapping generation boundaries.

### Задача 3 / PR 3: PSD и absolute bandpower

- Цель: корректность спектральных единиц до подключения I/O; dependencies: задачи 1–2.
- Create: `internal/dsp/spectrum.go`, `internal/dsp/bands.go`, `internal/bci/testdata/provenance.md`.
- Modify: `go.mod`, `go.sum`, `vendor/modules.txt`, `THIRD_PARTY_NOTICES`; Create: выбранные dependency files под `vendor/gonum.org/v1/gonum/` по vendor manifest.
- Test/Create: `internal/dsp/spectrum_test.go`, `internal/dsp/bands_test.go`, `internal/dsp/oracle_test.go`.
- [ ] RED: аналитические tones, независимый DFT, Parseval, DC/Nyquist, boundaries, zero/nonfinite; сначала зафиксировать ожидаемые values/units.
- [ ] Будущая проверка: `CGO_ENABLED=0 go test ./internal/dsp ./internal/bci -count=1`.
- [ ] GREEN: internal FFT adapter и mean/Hann/PSD; выполнить dependency/license/security review выбранной версии, не брать latest автоматически.
- [ ] Будущие dependency проверки: `go mod tidy -diff`, `go mod verify`, `go mod vendor -o .deps/vendor-check`, `diff -ru vendor .deps/vendor-check`.
- Артефакт: numerical core и dependency rationale; done: independent oracle совпадает в утверждённых tolerances, нет Python runtime и native imports.

### Задача 4 / PR 4: runner, overload и независимые sinks

- Цель: bounded execution и детерминированное завершение; dependencies: задачи 1–3.
- Create: `internal/bci/processor.go`, `internal/bci/runner.go`, `internal/bci/diagnostics.go`.
- Modify: `internal/bci/errors.go`; Test/Create: `internal/bci/runner_test.go`, `internal/bci/diagnostics_test.go`.
- [ ] RED: blocked required sink, optional sink overflow, acquisition exhaustion, processor error, simultaneous cancel/disconnect, cancellation при partial chunk.
- [ ] Будущая проверка: `CGO_ENABLED=0 go test ./internal/bci -run 'TestRunner|TestDiagnostics' -count=1`.
- [ ] GREEN: один compute worker, required sink fail-fast, bounded copies, первая причина ошибки, join и pool release.
- [ ] Будущая race проверка: `CGO_ENABLED=1 go test -race -shuffle=on ./internal/bci ./internal/dsp -count=1`.
- Артефакт: executable internal pipeline с fake source/sinks; done: overload явен, нет silent drops, очередь/slots ограничены, cancel не оставляет workers.

### Задача 5 / PR 5: реальные LSL adapters и первая вертикаль

- Цель: настоящий numeric outlet/inlet вокруг core без фильтров; dependencies: задачи 1–4.
- Create: `internal/adapters/lslsource/source.go`, `internal/adapters/lslsource/clock.go`, `internal/adapters/lslsink/sink.go`, `internal/adapters/lslsink/metadata.go`.
- Modify: `pkg/lsl/info.go`, `pkg/lsl/outlet.go` только additive metadata support при необходимости для feature provenance.
- Test/Create: `internal/adapters/lslsource/source_test.go`, `internal/adapters/lslsink/sink_test.go`, `internal/adapters/lslsink/roundtrip_integration_test.go`.
- [ ] RED: real test outlet → source/sample Pull → Chunk → N/H → features → outlet → проверочный inlet, а не mock Push.
- [ ] RED: известный ненулевой offset через fake clock boundary плюс real local correction, отсутствие double correction, partial chunks, stream loss/cancel.
- [ ] Будущая проверка: `./scripts/go.sh test -race -tags=integration ./internal/adapters/... ./pkg/lsl -count=1`.
- [ ] GREEN: initial/refresh correction, bounded sample aggregation, output units/labels/order, timestamp window-end; не добавлять native chunk API сейчас.
- Артефакт: библиотечная вертикаль по реальному LSL; done: inlet видит ожидаемые powers и mapped timestamps, source metadata и clocks сохранены.

### Задача 6 / PR 6: opt-in CLI и legacy UI compatibility

- Цель: доступный pipeline без нарушения monitor contracts; dependencies: задачи 4–5.
- Create: `cmd/golsl/pipeline.go`, `internal/adapters/legacyui/sink.go`.
- Modify: `cmd/golsl/config.go`, `cmd/golsl/main.go`; старый bridge не переписывать до доказанной необходимости.
- Test/Create: `cmd/golsl/pipeline_test.go`, `internal/adapters/legacyui/sink_test.go`; Test/Modify: `cmd/golsl/main_test.go`, `internal/web/server_test.go`, `internal/web/transport_test.go`.
- [ ] RED: старые CLI defaults и payload неизменны; pipeline invalid Fs/unit/channel expansion; UI slow client не останавливает required numeric sink.
- [ ] GREEN: proposed `pipeline -source-id ... -feature-window 2s -feature-hop 500ms`, отдельные feature outlet identity и limits; flags описать в help.
- [ ] Будущая проверка: `./scripts/go.sh test -race ./cmd/golsl ./internal/adapters/legacyui ./internal/web ./internal/bridge -count=1`.
- [ ] Будущий legacy smoke: `./scripts/go.sh build -race -o .deps/ci-bin/golsl ./cmd/golsl`, затем `./scripts/go.sh run -race ./cmd/smoke -demo .deps/ci-bin/golsl -timeout 30s`.
- Артефакт: opt-in CLI и backwards compatible monitor; done: `/healthz` прежний, `/ws` source units/timestamps, disconnect и shutdown подтверждены.

### Задача 7 / PR 7: e2e, fuzz и performance evidence

- Цель: отделить correctness от throughput и проверить реальные сбои; dependencies: задачи 5–6.
- Create: `cmd/smoke/features.go`, `cmd/smoke/features_test.go`, `internal/bci/fuzz_test.go`, `internal/bci/benchmark_test.go`, `internal/dsp/benchmark_test.go`.
- Modify: `cmd/smoke/main.go`; Test/Create: `internal/bci/pipeline_integration_test.go` с integration tag для native adapters и внешним пакетом `bci_test`, чтобы adapter → bci не создал цикл импортов.
- [ ] RED: feature smoke ловит неверные units/order/window-end и отсутствие outlet; slow sink вызывает ожидаемый failure, source disconnect и SIGINT не зависают.
- [ ] GREEN: proposed `-features` smoke запускает реальный source и pipeline, затем читает feature inlet; внешние process deadlines очищают дочерние процессы.
- [ ] Будущая команда: `./scripts/go.sh run -race ./cmd/smoke -features .deps/ci-bin/golsl -timeout 30s`; флаг пока не существует.
- [ ] Будущий fuzz: `CGO_ENABLED=0 go test ./internal/bci -run '^$' -fuzz FuzzChunkWindow -fuzztime 30s`.
- [ ] Будущий bench: `CGO_ENABLED=0 go test ./internal/bci ./internal/dsp -run '^$' -bench . -benchmem -count=5`.
- Артефакт: raw bench outputs и correctness evidence отдельно; done: размеры/allocations/bounds зафиксированы, measured numbers не подменяются targets.

### Задача 8 / PR 8: native-free CI без ослабления gates

- Цель: Linux/macOS проверяют core независимо от liblsl; dependencies: задачи 3–7.
- Create: `.github/workflows/core.yml`; Modify: `.github/workflows/ci.yml` для feature smoke и `.github/workflows/release.yml` для обязательного core gate.
- Test/Modify: `scripts/test-workflow-concurrency.py`; Test: существующие workflow validation и release policy checks.
- [ ] RED: workflow test требует unique concurrency group, minimum/stable Go и обе ОС; новый gate не должен обходиться release workflow.
- [ ] GREEN: standalone `CGO_ENABLED=0 go test ./internal/bci ./internal/dsp -count=1` без `scripts/go.sh`, без bootstrap и native adapters.
- [ ] Будущие проверки: `python3 scripts/test-workflow-concurrency.py`, `bash scripts/test-release-policy.sh`, `actionlint -color`.
- [ ] Сохранить `./scripts/go.sh vet -tags=integration ./...` и `./scripts/go.sh test -race -shuffle=on -count=1 -tags=integration ./...` в native matrix.
- Артефакт: CI definitions и фактические CI links; done: macOS/Linux native + core, vendor, docs, CodeQL, dependency review, govulncheck остаются обязательными.

### Задача 9 / PR 9: документация, evidence и подготовка версии

- Цель: описать проверенный полный MVP без переписывания истории; dependencies: задачи 5–8.
- Create: `docs/evidence/bci-mvp.md`, `docs/en/bci-pipeline.md`, `docs/ru/bci-pipeline.md`, `docs/zh_CN/bci-pipeline.md`.
- Modify: `README.md`, `README.ru.md`, `README.zh-CN.md`, `CHANGELOG.md`, `docs/releases/runbook.md`.
- Modify: `docs/en/index.md`, `docs/ru/index.md`, `docs/zh_CN/index.md`, `docs/en/architecture.md`, `docs/ru/architecture.md`, `docs/zh_CN/architecture.md`.
- Modify: `docs/en/configuration.md`, `docs/ru/configuration.md`, `docs/zh_CN/configuration.md`, `docs/en/api.md`, `docs/ru/api.md`, `docs/zh_CN/api.md`.
- Modify: `docs/en/protocol.md`, `docs/ru/protocol.md`, `docs/zh_CN/protocol.md`, `docs/en/operations.md`, `docs/ru/operations.md`, `docs/zh_CN/operations.md`.
- Test: `docs/build.py`; конфигурацию nav менять лишь в соответствующих существующих файлах, найденных при реализации чтением build.py.
- [ ] RED: checklist выявляет отсутствие clocks/units/overflow/protocol migration и переводов; документационные проверки не требуют искусственного broken build.
- [ ] GREEN: заполнить новый evidence report только реальными результатами с OS/arch/Go/liblsl/config/commands/date/raw artifacts и известными ограничениями.
- [ ] Будущая проверка: `python docs/build.py --all --strict`; `docs/testing.md` сохранить архивным, obsolete `internal/stream` объяснить в новом report.
- Артефакт: трёхъязычные docs и release proposal; done: документация различает shipped/proposed, source units/feature units и legacy/new protocols.

### Задача 10 / после MVP: chunk native API по измерениям

- Цель: оптимизировать acquisition только при подтверждённой цене sample calls; dependencies: задача 7, сравнимый benchmark baseline.
- Create: `pkg/lsl/chunk.go`, `pkg/lsl/chunk_test.go`, `pkg/lsl/chunk_integration_test.go`; Modify: `internal/adapters/lslsource/source.go` только при выборе API.
- Test/Create: `pkg/lsl/chunk_benchmark_test.go`; RED: partial count, timestamp vector, lengths, cancel/Close/concurrent access и sample/chunk parity.
- [ ] Сверить symbols/signatures/element-vs-sample capacities/error semantics с `.deps/lsl.framework/Versions/A/include/lsl_c.h` либо `.deps/liblsl/include/lsl_c.h` и включёнными headers именно 1.17.7.
- [ ] Будущая проверка: `./scripts/go.sh test -race -tags=integration ./pkg/lsl -count=1`; bench: `./scripts/go.sh test ./pkg/lsl -run '^$' -bench 'Sample|Chunk' -benchmem -count=5`.
- [ ] GREEN только при измеримом выигрыше и корректном ABI; иначе артефакт — решение оставить sample adapter без создания нового public API.
- Done: sample Pull/Push сохранены, caller-owned buffers и timestamp semantics документированы, liblsl pin не обновлён скрытно.

### Задача 11 / после MVP: causal фильтры

- Цель: optional notch/bandpass без изменения unfiltered baseline; dependencies: задачи 7–9, отдельный filter ADR.
- Create: `internal/dsp/filter.go`, `internal/dsp/filter_test.go`, `internal/dsp/filter_response_test.go`; Modify: `internal/bci/processor.go`, `cmd/golsl/pipeline.go`.
- [ ] RED: impulse/step/tones, chunk partition invariance, reset, long bounded noise, poles/stability, amplitude и phase response.
- [ ] GREEN: causal SOS biquads, filter default off; proposed notch 50Hz Q=30 (60Hz opt-in), bandpass 1–40Hz, Butterworth prototype order 2 с явным resulting order.
- [ ] Требовать Nyquist margin, finite coefficients, poles внутри unit circle; запрет online `filtfilt`, который требует будущих samples.
- [ ] Warmup вычислять по settling envelope до 1e-3 и публиковать длительность; после reset подавлять features до filter warmup + полного окна N.
- [ ] Будущая проверка: `CGO_ENABLED=0 go test ./internal/dsp ./internal/bci -count=1`; затем повторить native e2e с filter provenance.
- Артефакт: response plots/table и documented phase/group delay; done: timestamps остаются window-end, filter delay описана отдельно, baseline без фильтров сохранён.

## 7. Диагностика и provisional budgets

- Counters: samples/chunks accepted, partial chunks, invalid data, detected gaps, resets, overloads, discarded-on-shutdown, feature frames и sink failures.
- Gauges: queue depth/capacity, pool outstanding/free, ring fill, correction age/offset, current warmup/running state.
- Histograms: acquisition chunk fill latency, queue residence, compute/window time, feature publish duration, source age; bounded predefined buckets.
- Labels только из фиксированного множества stage/sink-kind/reason; не использовать source_id, UID, session, channel label, timestamps или error strings как labels.
- Identity и config digest доступны в bounded status/log record, не на каждом sample; логи ошибок rate-limit, без EEG payload по умолчанию.
- Provisional workload: 8×250Hz baseline и 32×1000Hz stress; это план тестов, не подтверждённая производительность.
- Provisional targets: application working memory <=64MiB для baseline без native buffers; steady-state core reuse без allocations на каждый sample.
- Chunk B=25/Fs=250 добавляет до ~100ms накопления; среднее зависит от flush/поступления и должно измеряться, не выдаётся за latency result.
- Provisional p99 compute < H/Fs, queue residence < одного hop и processing latency после window-ready <100ms baseline; провал требует анализа/перенастройки, не silent drop.
- Window readiness требует N samples (~2s), cadence 0.5s; эти задержки не включать скрытно в «быстрый FFT» benchmark.
- Сравнивать hop overlap correlation на controlled noise отдельно; throughput измерять windows/s и samples/s, correctness — oracle/units/timestamps.
- Bench report фиксирует CPU/OS/arch/toolchain/FFT version/N/H/B/C, warmup, repetitions и allocations; race runs не использовать как throughput baseline.

## 8. Версия, релиз и миграция

- Факт: 0.1.0 notes сейчас draft. Ни этот план, ни имя ветки не утверждают, что версия опубликована.
- Рекомендация: завершить monitor release line отдельно; pipeline как additive opt-in кандидат следующей minor 0.2.0 после MVP gates.
- Если 0.1.0 ещё не выпущена, решение включать ли MVP в первоначальный scope принять отдельным release review; default не задерживать monitor ради pipeline.
- Предлагаемые будущие notes: `docs/releases/v0.2.0.md`; создавать только после выбора версии, не менять draft 0.1.0 на ложный published status.
- Следовать существующему maintenance-branch runbook, permanent tags и source-only policy; этот документ не разрешает tagging/push/publication.
- Протокол старого `/ws` остаётся v1 по поведению; новое feature schema получает explicit version, отдельный endpoint только в последующей UI итерации.
- Отдельно описать переход клиента: сохранить старую подписку для waveform; новый numeric feature outlet выбирать по feature identity и проверять units/order/schema.
- В release notes перечислить новые flags, cgo-free область, limits, overload exit, clocks и supported platforms только по свежим evidence.

## 9. Acceptance matrix

| Требование | Будущее доказательство | Критерий принятия |
| --- | --- | --- |
| Private native-free core | Задачи 1–3/8, CGO_ENABLED=0 на обеих ОС | Core тестируется без liblsl и не импортирует adapters. |
| Chunk ownership/bounds | Pool tests, race/fuzz, cancel paths | K не растёт, alias mutation отсутствует, slots возвращены. |
| N/H correctness | Split-invariant tests и reset fixtures | Окна только полные, без пересечения gap/segment. |
| PSD physical correctness | DFT oracle, Parseval, tones/boundaries | DC/Nyquist и units верны в утверждённой tolerance. |
| Clock correctness | Fake offset + real correction e2e | Raw сохранён, один mapping, feature timestamp = mapped window-end. |
| Реальный transport | Source LSL → core → feature outlet → inlet | Проверены powers, статические metadata/order и mapped timestamps; sequence/segment проверяются отдельно на внутреннем FeatureFrame, mock transport недостаточен. |
| Backpressure | Required slow sink/overload test | Явный fail-fast, bounded memory, UI не блокирует required path. |
| Lifecycle | Cancel/disconnect/SIGINT и watchdog | Нет потерянных slots/workers; native shutdown limitations записаны. |
| Совместимость | Старые API tests/demo smoke/UI smoke | CLI, payload, units, raw clocks, health и disconnect сохранены. |
| UI smoke | Реальный browser desktop/mobile на demo | Waveforms/statistics обновляются, reconnect работает, JS errors отсутствуют. |
| CI/security/docs | macOS/Linux matrix и все текущие gates | Нет исключений для новой зависимости или отключённых checks. |
| Evidence/release honesty | Новый docs/evidence/bci-mvp.md | Отдельно measured/target/unverified, архив не переписан. |

## 10. Риски и будущие решения

| Риск/решение | Рекомендованный default и условие пересмотра |
| --- | --- |
| Реальный jitter отличается от синтетики | Строгая configurable проверка; пересматривать thresholds по evidence, не добавлять скрытый resampler. |
| TimeCorrection блокирует Pull через mutex | Редкий bounded refresh; измерить residence/gaps, не запускать конкурентные C calls в обход lifetime lock. |
| Clock drift/jump и uncertain offset | Age/refresh/segment policy обязательны; multisource alignment отложен. |
| Feature provenance не помещается в текущий Info | Additive metadata extension только для нового outlet, существующие XML/JSON regression tests обязательны. |
| Memory target не учитывает native/socket overhead | Отдельно measured RSS и core allocation budget; не заявлять total bound по одной формуле pool. |
| Native Push зависает | Проверить 1.17.7 и watchdog; строгая cancellation гарантия требует отдельного design, не утечки goroutines. |
| 2*C превышает 256 | MVP ограничить 128 input channels; multi-outlet splitting — отдельное будущее решение. |
| FFT dependency/version | Выбрать при реализации с license/Go/vendor/security evidence; не считать версию выбранной сейчас. |
| UI adapter требует слишком много копий | Сначала bounded copies и старый disconnect; refcount только после benchmark и нового ownership ADR. |
| Public API преждевременен | Два независимых потребителя, затем API ADR и versioning; до этого internal-only. |
| Клиническая интерпретация powers | Development/inspection only; декодер, calibration и validation отдельные проекты. |
| Release scope пересекается с подготовкой 0.1 | Сохранить monitor line, рекомендовать отдельную 0.2 minor; проверить реальное состояние релизов при реализации. |

## 11. Первичные источники и статус проверки

Hermes прочитал страницы LSL time synchronization, Gonum fourier и Go sync при проверке плана. Страница inlet reference вернула HTTP 403; её содержимое в этом запросе не подтверждено, поэтому ABI и точную семантику chunk API обязательно проверить по закреплённым заголовкам при реализации.
- [LSL time synchronization](https://labstreaminglayer.readthedocs.io/info/time_synchronization.html): clock domains и явная correction.
- [liblsl inlet reference](https://labstreaminglayer.readthedocs.io/projects/liblsl/ref/inlet.html): inlet/chunks; ABI сверять с закреплёнными headers 1.17.7.
- [Gonum fourier](https://pkg.go.dev/gonum.org/v1/gonum/dsp/fourier): FFT candidate, не автоматически выбранная версия.
- [Go sync.Pool](https://pkg.go.dev/sync#Pool): Pool не является bounded allocator.

**Итоговый status: только план. Реализация, сборки, установки и публикация не выполнялись; проверки реализации НЕ выполнены. Hermes выполнил read-only проверку Git и просмотр документа; изменён только файл плана.**
