package stats

import "testing"

func TestInterfaceWindow(t *testing.T) {
	var window InterfaceWindow
	for _, step := range []struct {
		raw   Traffic
		reset bool
		want  Traffic
	}{
		{Traffic{50, 80}, false, Traffic{}},
		{Traffic{70, 90}, false, Traffic{20, 10}},
		{Traffic{70, 90}, false, Traffic{20, 10}},
		{Traffic{70, 90}, true, Traffic{20, 10}},
		{Traffic{70, 90}, false, Traffic{}},
		{Traffic{1, 200}, false, Traffic{}},
		{Traffic{4, 201}, false, Traffic{3, 1}},
	} {
		if got := window.Read(step.raw, step.reset); got != step.want {
			t.Fatalf("read(%+v, %v) = %+v, want %+v", step.raw, step.reset, got, step.want)
		}
	}
}
