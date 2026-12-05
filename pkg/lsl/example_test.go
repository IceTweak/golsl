package lsl_test

import (
	"fmt"

	"github.com/IceTweak/golsl/pkg/lsl"
)

func ExampleNewOutlet() {
	outlet, err := lsl.NewOutlet(lsl.Info{
		Name:         "golsl-example",
		Type:         "Example",
		ChannelCount: 1,
		Synthetic:    true,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	defer outlet.Close()

	if err := outlet.Push([]float64{42}, lsl.LocalClock()); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("published one synthetic sample")
	// Output: published one synthetic sample
}
