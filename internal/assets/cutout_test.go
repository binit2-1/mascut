package assets

import "testing"

func frame(alpha func(x, y int) byte) []byte {
	px := make([]byte, cutGrid*cutGrid)
	for i := range px {
		px[i] = alpha(i%cutGrid, i/cutGrid)
	}
	return px
}

func TestCutoutsThatWipedThePictureAreRefused(t *testing.T) {
	box := func(a byte) []byte {
		return frame(func(x, y int) byte {
			if x >= 32 && x < 96 && y >= 64 && y < 96 {
				return a
			}
			return 0
		})
	}
	good := measure(box(255))
	if good.problem() != nil || good.x < 0.2 || good.x > 0.25 || good.w < 0.5 || good.w > 0.53 {
		t.Fatalf("a clean cutout: %+v, %v", good, good.problem())
	}
	for name, px := range map[string][]byte{
		"empty":         box(0),
		"ghost":         box(120),
		"nothing gone":  frame(func(int, int) byte { return 255 }),
		"mostly wiped":  frame(func(x, y int) byte { return byte(255 * b2i(x < 8 && y < 8)) }),
		"clip gone bad": append(box(255), append(box(0), box(0)...)...),
	} {
		if measure(px).problem() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
