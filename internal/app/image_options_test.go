package app

import "testing"

// 画幅字符串 → /image composer 选项 id（抓包值）。
func TestImageAspectOption(t *testing.T) {
	want := map[string]int{
		"9:16": 59,
		"3:4":  60,
		"1:1":  61,
		"4:3":  62,
		"16:9": 63,
	}
	for in, id := range want {
		got, ok := imageAspectOption(in)
		if !ok || got != id {
			t.Fatalf("%s: got (%d,%v), want (%d,true)", in, got, ok, id)
		}
	}
	if _, ok := imageAspectOption("2:1"); ok {
		t.Fatal("2:1 should not be native")
	}
	if _, ok := imageAspectOption(""); ok {
		t.Fatal("empty aspect should not be native")
	}
}

func TestShapeImageRequestWithAspect(t *testing.T) {
	inner := make([]interface{}, innerSlots)
	inner[0] = []interface{}{"draw a cat", 0, nil, nil, nil, nil, 0}

	shapeImageRequest(inner, "16:9")

	slots, ok := inner[55].([]interface{})
	if !ok || len(slots) != 1 {
		t.Fatalf("inner[55] shape = %#v", inner[55])
	}
	pair, ok := slots[0].([]interface{})
	if !ok || len(pair) != 2 || pair[0] != 63 || pair[1] != 65 {
		t.Fatalf("composer options = %#v, want [63,65]", slots[0])
	}

	msg, _ := inner[0].([]interface{})
	if len(msg) < 10 {
		t.Fatalf("message grew to %d, want >= 10", len(msg))
	}
	extras, _ := msg[9].([]interface{})
	if len(extras) < 7 {
		t.Fatalf("extras grew to %d, want >= 7", len(extras))
	}
	tuple, ok := extras[6].([]interface{})
	if !ok || len(tuple) != 2 {
		t.Fatalf("extras[6] = %#v", extras[6])
	}
	ratio, ok := tuple[1].([]interface{})
	if !ok || len(ratio) != 4 || ratio[0] != nil || ratio[1] != "16:9" || ratio[2] != 2 || ratio[3] != 1 {
		t.Fatalf("ratio tuple = %#v, want [nil,16:9,2,1]", tuple[1])
	}
}

func TestShapeImageRequestWithoutAspect(t *testing.T) {
	inner := make([]interface{}, innerSlots)
	inner[0] = []interface{}{"draw a cat", 0, nil, nil, nil, nil, 0}

	shapeImageRequest(inner, "")

	slots, _ := inner[55].([]interface{})
	pair, _ := slots[0].([]interface{})
	if len(pair) != 1 || pair[0] != 65 {
		t.Fatalf("composer options = %#v, want [65] only", pair)
	}
	msg, _ := inner[0].([]interface{})
	extras, _ := msg[9].([]interface{})
	tuple, _ := extras[6].([]interface{})
	ratio, _ := tuple[1].([]interface{})
	if ratio[1] != nil {
		t.Fatalf("native aspect = %#v, want nil", ratio[1])
	}
}

// 保留 prompt 和对已有字段的写入。
func TestShapeImageRequestKeepsPrompt(t *testing.T) {
	inner := make([]interface{}, innerSlots)
	inner[0] = []interface{}{"keep me", 0, nil, []interface{}{"ref"}, nil, nil, 0}
	shapeImageRequest(inner, "1:1")
	msg, _ := inner[0].([]interface{})
	if msg[0] != "keep me" || msg[3] == nil {
		t.Fatalf("prompt/refs lost: %#v", msg)
	}
}

func TestMediaHasAlpha(t *testing.T) {
	png := func(colorType byte) []byte {
		b := make([]byte, 33)
		copy(b, []byte("\x89PNG\r\n\x1a\n"))
		b[25] = colorType
		return b
	}
	cases := []struct {
		name string
		data []byte
		want bool
	}{
		{"rgba", png(6), true},
		{"gray+alpha", png(4), true},
		{"rgb", png(2), false},
		{"jpeg", []byte("\xff\xd8\xff\xe0not-a-png"), false},
		{"short", []byte("PNG"), false},
	}
	for _, c := range cases {
		if got := mediaHasAlpha(MediaArtifact{Data: c.data}); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
