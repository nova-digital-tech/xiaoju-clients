package page

import "testing"

// Cards and wide plates write minutes with two digits; longer times are kept.
func TestTwoDigits(t *testing.T) {
	for in, want := range map[string]string{"9:42": "09:42", "1:00": "01:00", "10:00": "10:00", "120:00": "120:00", "": ""} {
		if got := twoDigits(in); got != want {
			t.Errorf("twoDigits(%q) = %q, want %q", in, got, want)
		}
	}
}
