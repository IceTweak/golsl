package lsl

import "testing"

func TestParseSourceMetadata(t *testing.T) {
	// Given the XML returned by lsl_get_fullinfo / lsl_get_xml.
	xml := `<info><name>EEG</name><type>EEG</type><source_id>device-1</source_id><uid>abc</uid><channel_count>1</channel_count><nominal_srate>250</nominal_srate><desc><channels><channel><label>Fp1</label><unit>microvolts</unit><type>EEG</type></channel></channels><synthetic>true</synthetic></desc></info>`
	// When source metadata is decoded.
	info, err := ParseInfo(xml)
	if err != nil {
		t.Fatal(err)
	}
	// Then real source labels, units and synthetic provenance survive.
	if info.SourceID != "device-1" || info.ChannelMetadata[0].Label != "Fp1" || info.ChannelMetadata[0].Unit != "microvolts" || !info.Synthetic {
		t.Fatalf("%+v", info)
	}
}

func TestOutletAcceptsOmittedChannelMetadata(t *testing.T) {
	outlet, err := NewOutlet(Info{Name: "minimal", ChannelCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer outlet.Close()
	if err := outlet.Push([]float64{42}, LocalClock()); err != nil {
		t.Fatal(err)
	}
}
