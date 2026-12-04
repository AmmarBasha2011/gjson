package gjson

import "testing"

// A top-level JSON string scalar must not be searched for array/object
// syntax inside its text: paths cannot exist in a scalar document.
func TestTopLevelStringScalarNoPhantomArray(t *testing.T) {
	for _, js := range []string{`"[0"`, `"[0]"`, `"a[0]b"`, `"["`, `"[[[["`, `"[1,2,3]"`} {
		for _, path := range []string{"0", "1", "#"} {
			if r := Get(js, path); r.Exists() {
				t.Errorf("Get(%q, %q) = %q; want no result for a string scalar", js, path, r.Raw)
			}
			if r := GetBytes([]byte(js), path); r.Exists() {
				t.Errorf("GetBytes(%q, %q) = %q; want no result for a string scalar", js, path, r.Raw)
			}
		}
	}
	// control: genuine arrays still match
	if r := Get(`[9,8]`, "0"); !r.Exists() || r.Int() != 9 {
		t.Errorf("control failed: %v", r)
	}
	// string content with escaped quotes must not reopen the scan
	if r := Get(`"a\"[0]"`, "0"); r.Exists() {
		t.Errorf("Get on string with escaped quote phantomed: %q", r.Raw)
	}
	// whitespace before a string scalar
	if r := Get("  \n\t `\"[0]`", "0"); r.Exists() {
		t.Errorf("Get on whitespace-prefixed string phantomed: %q", r.Raw)
	}
	// Result.Get on a string result must not phantom either
	if r := Parse(`"[0]"`).Get("0"); r.Exists() {
		t.Errorf("Result.Get on string scalar phantomed: %q", r.Raw)
	}
}
