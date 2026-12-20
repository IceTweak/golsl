package lsl

import "testing"

func TestFeatureProvenanceParse(t *testing.T) {
	info, err := ParseInfo("<info><name>powers</name><channel_count>2</channel_count><nominal_srate>2</nominal_srate><desc><bci><schema>1</schema><estimator>periodic-hann-mean</estimator></bci></desc></info>")
	if err != nil || info.BCI == nil || info.BCI.Schema != "1" || info.BCI.Estimator != "periodic-hann-mean" {
		t.Fatal(info, err)
	}
}
