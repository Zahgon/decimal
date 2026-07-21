package decimal

type floatInfo struct {
	mantbits uint
	expbits  uint
	bias     int
}

var float32info = floatInfo{23, 8, -127}
var float64info = floatInfo{52, 11, -1023}

func roundShortest(d *decimal, mant uint64, exp int, flt *floatInfo) {
	_ = "STUB: not implemented"
	return
}
