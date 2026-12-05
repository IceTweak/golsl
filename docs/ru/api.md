# Go API

Импортируйте `github.com/IceTweak/golsl/pkg/lsl` для работы с числовыми потоками LSL. `NewOutlet(info)` публикует значения `float64`. Допустимы 1–256 каналов, необязательные описания каналов и конечная номинальная частота. Ноль означает нерегулярный поток. `Connect(ctx, selector)` открывает один inlet и возвращает полные метаданные `Info`. Задайте идентификатор источника или имя и тип. `ParseInfo` читает XML-описание LSL и подставляет отсутствующие метки каналов.

## Владение дескрипторами и буферы

Успешно созданным inlet или outlet владеет вызывающий код. Храните указатель, вызовите `defer handle.Close()` и избегайте копирования дескриптора. Повторное закрытие безопасно, нативные вызовы одного дескриптора выполняются последовательно. Контекст ограничивает отдельный вызов `Connect`, `Pull` или `TimeCorrection`. Отмена контекста сохраняет открытый дескриптор. При обнаружении проверка отмены выполняется между ожиданиями до 600 мс. Открытие, чтение метаданных, получение отсчёта и коррекция используют нативные вызовы с ожиданием до 150 мс. Для отмены Go должен дождаться возврата из liblsl.

Для `Pull` выделите ровно `Info.ChannelCount` элементов. Не обращайтесь к срезу до возврата вызова, копируйте значения, если они нужны другому потребителю после следующего чтения. `Push` требует столько же значений и положительную конечную метку времени LSL. Сохраняйте срез неизменным до возврата вызова. `Pull` возвращает метку источника. При необходимости перевести её на часы приёмника прибавьте результат `TimeCorrection(ctx)`.

Проверяйте `lsl.ErrAmbiguous`, `lsl.ErrClosed` и стандартные ошибки контекста через `errors.Is`. Для получения операции и кода ошибки liblsl используйте `errors.As` с типом `*lsl.NativeError`.

## Нативные зависимости в другом модуле

Установите liblsl 1.17.7 и C-компилятор, включите `CGO_ENABLED=1`. В Linux используйте пути из [раздела установки](install.md), передавая флаги компилятора и линковщика при сборке за пределами этого репозитория. На macOS укажите абсолютный путь к `lsl.framework/Versions/A/include` в `CGO_CFLAGS`. В `CGO_LDFLAGS` укажите `-F` и `-Wl,-rpath,` с путём к родительскому каталогу framework. Архитектура liblsl должна совпадать при сборке и запуске.

## Пример обмена

Сохраните программу как `.deps/lsl-example.go` и запустите `./scripts/go.sh run .deps/lsl-example.go` из подготовленной копии репозитория. Программа публикует один отсчёт нерегулярного потока и принимает его через нативный транспорт. Результат — строка `received 42` с меткой времени LSL источника.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/IceTweak/golsl/pkg/lsl"
)

func main() {
	if err := roundTrip(); err != nil {
		log.Fatal(err)
	}
}

func roundTrip() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := fmt.Sprintf("golsl-example-%d", os.Getpid())
	out, err := lsl.NewOutlet(lsl.Info{
		Name: "golsl example", Type: "Example", SourceID: id,
		ChannelCount: 1, Synthetic: true,
	})
	if err != nil {
		return err
	}
	defer out.Close()

	in, info, err := lsl.Connect(ctx, lsl.Selector{SourceID: id})
	if err != nil {
		return err
	}
	defer in.Close()

	if err := out.Push([]float64{42}, lsl.LocalClock()); err != nil {
		return err
	}
	values := make([]float64, info.ChannelCount)
	timestamp, err := in.Pull(ctx, values)
	if err != nil {
		return err
	}
	fmt.Printf("received %g at LSL time %.6f s\n", values[0], timestamp)
	return nil
}
```
