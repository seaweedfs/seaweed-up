package spec

import (
	"bytes"
	"strings"
	"testing"
)

func TestFilerServerSpec_WriteToBuffer_DataCenterAndRack(t *testing.T) {
	f := &FilerServerSpec{Ip: "10.0.0.2", Port: 8888, DataCenter: "us-east-1a", Rack: "r1"}
	var buf bytes.Buffer
	f.WriteToBuffer([]string{"10.0.0.1:9333"}, &buf)
	got := buf.String()
	for _, want := range []string{"dataCenter=us-east-1a\n", "rack=r1\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in options:\n%s", want, got)
		}
	}

	buf.Reset()
	(&FilerServerSpec{Ip: "10.0.0.2", Port: 8888}).WriteToBuffer(nil, &buf)
	if got := buf.String(); strings.Contains(got, "dataCenter=") || strings.Contains(got, "rack=") {
		t.Errorf("unset dataCenter/rack must be omitted:\n%s", got)
	}
}
