package decimal

import (
	"database/sql/driver"
	"math/big"
	"regexp"
	"sync"
)

var DivisionPrecision = 16

var PowPrecisionNegativeExponent = 16

var MarshalJSONWithoutQuotes = false

var TrimTrailingZeros = true

var UseScientificNotation = false

var ExpMaxIterations = 1000

var Zero = Decimal{}

var zeroInt = big.NewInt(0)
var oneInt = big.NewInt(1)
var twoInt = big.NewInt(2)
var fourInt = big.NewInt(4)
var fiveInt = big.NewInt(5)
var tenInt = big.NewInt(10)
var twentyInt = big.NewInt(20)

var factorials = []Decimal{New(1, 0)}
var factorialsMutex sync.RWMutex

type Decimal struct {
	value *big.Int

	exp int32
}

func (d Decimal) getValue() *big.Int { _ = "STUB: not implemented"; return nil }

func New(value int64, exp int32) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func NewFromInt(value int64) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func NewFromInt32(value int32) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func NewFromUint64(value uint64) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func NewFromBigInt(value *big.Int, exp int32) Decimal {
	_ = "STUB: not implemented"
	return *new(Decimal)
}

func NewFromBigRat(value *big.Rat, precision int32) Decimal {
	_ = "STUB: not implemented"
	return *new(Decimal)
}

func NewFromString(value string) (Decimal, error) {
	_ = "STUB: not implemented"
	return *new(Decimal), nil
}

func NewFromFormattedString(value string, replRegexp *regexp.Regexp) (Decimal, error) {
	_ = "STUB: not implemented"
	return *new(Decimal), nil
}

func RequireFromString(value string) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func NewFromFloat(value float64) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func NewFromFloat32(value float32) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func newFromFloat(val float64, bits uint64, flt *floatInfo) Decimal {
	_ = "STUB: not implemented"
	return *new(Decimal)
}

func NewFromFloatWithExponent(value float64, exp int32) Decimal {
	_ = "STUB: not implemented"
	return *new(Decimal)
}

func (d Decimal) Copy() Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) rescale(exp int32) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) Abs() Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) Add(d2 Decimal) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) Sub(d2 Decimal) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) Neg() Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) Mul(d2 Decimal) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) Shift(shift int32) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) Div(d2 Decimal) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) QuoRem(d2 Decimal, precision int32) (Decimal, Decimal) {
	_ = "STUB: not implemented"
	return *new(Decimal), *new(Decimal)
}

func (d Decimal) DivRound(d2 Decimal, precision int32) Decimal {
	_ = "STUB: not implemented"
	return *new(Decimal)
}

func (d Decimal) Mod(d2 Decimal) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) Pow(d2 Decimal) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) PowWithPrecision(d2 Decimal, precision int32) (Decimal, error) {
	_ = "STUB: not implemented"
	return *new(Decimal), nil
}

func (d Decimal) PowInt32(exp int32) (Decimal, error) {
	_ = "STUB: not implemented"
	return *new(Decimal), nil
}

func (d Decimal) PowBigInt(exp *big.Int) (Decimal, error) {
	_ = "STUB: not implemented"
	return *new(Decimal), nil
}

func (d Decimal) powBigIntWithPrecision(exp *big.Int, precision int32) (Decimal, error) {
	_ = "STUB: not implemented"
	return *new(Decimal), nil
}

func (d Decimal) ExpHullAbrham(overallPrecision uint32) (Decimal, error) {
	_ = "STUB: not implemented"
	return *new(Decimal), nil
}

func (d Decimal) ExpTaylor(precision int32) (Decimal, error) {
	_ = "STUB: not implemented"
	return *new(Decimal), nil
}

func (d Decimal) Ln(precision int32) (Decimal, error) {
	_ = "STUB: not implemented"
	return *new(Decimal), nil
}

func (d Decimal) NumDigits() int { _ = "STUB: not implemented"; return 0 }

func (d Decimal) IsInteger() bool { _ = "STUB: not implemented"; return false }

func abs(n int32) int32 { _ = "STUB: not implemented"; return 0 }

func (d Decimal) Cmp(d2 Decimal) int { _ = "STUB: not implemented"; return 0 }

func (d Decimal) Compare(d2 Decimal) int { _ = "STUB: not implemented"; return 0 }

func (d Decimal) Equal(d2 Decimal) bool { _ = "STUB: not implemented"; return false }

func (d Decimal) Equals(d2 Decimal) bool { _ = "STUB: not implemented"; return false }

func (d Decimal) GreaterThan(d2 Decimal) bool { _ = "STUB: not implemented"; return false }

func (d Decimal) GreaterThanOrEqual(d2 Decimal) bool { _ = "STUB: not implemented"; return false }

func (d Decimal) LessThan(d2 Decimal) bool { _ = "STUB: not implemented"; return false }

func (d Decimal) LessThanOrEqual(d2 Decimal) bool { _ = "STUB: not implemented"; return false }

func (d Decimal) Sign() int { _ = "STUB: not implemented"; return 0 }

func (d Decimal) IsPositive() bool { _ = "STUB: not implemented"; return false }

func (d Decimal) IsNegative() bool { _ = "STUB: not implemented"; return false }

func (d Decimal) IsZero() bool { _ = "STUB: not implemented"; return false }

func (d Decimal) Exponent() int32 { _ = "STUB: not implemented"; return 0 }

func (d Decimal) Coefficient() *big.Int { _ = "STUB: not implemented"; return nil }

func (d Decimal) CoefficientInt64() int64 { _ = "STUB: not implemented"; return 0 }

func (d Decimal) IntPart() int64 { _ = "STUB: not implemented"; return 0 }

func (d Decimal) BigInt() *big.Int { _ = "STUB: not implemented"; return nil }

func (d Decimal) BigFloat() *big.Float { _ = "STUB: not implemented"; return nil }

func (d Decimal) Rat() *big.Rat { _ = "STUB: not implemented"; return nil }

func (d Decimal) Float64() (f float64, exact bool) { _ = "STUB: not implemented"; return 0, false }

func (d Decimal) InexactFloat64() float64 { _ = "STUB: not implemented"; return 0 }

func (d Decimal) String() string { _ = "STUB: not implemented"; return "" }

func (d Decimal) StringFixed(places int32) string { _ = "STUB: not implemented"; return "" }

func (d Decimal) StringFixedBank(places int32) string { _ = "STUB: not implemented"; return "" }

func (d Decimal) StringFixedCash(interval uint8) string { _ = "STUB: not implemented"; return "" }

func (d Decimal) Round(places int32) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) RoundCeil(places int32) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) RoundFloor(places int32) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) RoundUp(places int32) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) RoundDown(places int32) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) RoundBank(places int32) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) RoundCash(interval uint8) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) Floor() Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) Ceil() Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) Truncate(precision int32) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d *Decimal) UnmarshalJSON(decimalBytes []byte) error { _ = "STUB: not implemented"; return nil }

func (d Decimal) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (d *Decimal) UnmarshalBinary(data []byte) error { _ = "STUB: not implemented"; return nil }

func (d Decimal) MarshalBinary() (data []byte, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *Decimal) Scan(value interface{}) error { _ = "STUB: not implemented"; return nil }

func (d Decimal) Value() (driver.Value, error) {
	_ = "STUB: not implemented"
	return *new(driver.Value), nil
}

func (d *Decimal) UnmarshalText(text []byte) error { _ = "STUB: not implemented"; return nil }

func (d Decimal) MarshalText() (text []byte, err error) { _ = "STUB: not implemented"; return nil, nil }

func (d Decimal) GobEncode() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (d *Decimal) GobDecode(data []byte) error { _ = "STUB: not implemented"; return nil }

func (d *Decimal) DecodeSpanner(val interface{}) error { _ = "STUB: not implemented"; return nil }

func (d Decimal) EncodeSpanner() (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

func (d Decimal) StringScaled(exp int32) string { _ = "STUB: not implemented"; return "" }

func (d Decimal) string(trimTrailingZeros, useScientificNotation bool) string {
	_ = "STUB: not implemented"
	return ""
}

func (d Decimal) ScientificNotationString() string { _ = "STUB: not implemented"; return "" }

func Min(first Decimal, rest ...Decimal) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func Max(first Decimal, rest ...Decimal) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func Sum(first Decimal, rest ...Decimal) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func Avg(first Decimal, rest ...Decimal) Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func RescalePair(d1 Decimal, d2 Decimal) (Decimal, Decimal) {
	_ = "STUB: not implemented"
	return *new(Decimal), *new(Decimal)
}

func unquoteIfQuoted(value string) string { _ = "STUB: not implemented"; return "" }

type NullDecimal struct {
	Decimal Decimal
	Valid   bool
}

func NewNullDecimal(d Decimal) NullDecimal { _ = "STUB: not implemented"; return *new(NullDecimal) }

func (d *NullDecimal) Scan(value interface{}) error { _ = "STUB: not implemented"; return nil }

func (d NullDecimal) Value() (driver.Value, error) {
	_ = "STUB: not implemented"
	return *new(driver.Value), nil
}

func (d *NullDecimal) UnmarshalJSON(decimalBytes []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func (d NullDecimal) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (d *NullDecimal) UnmarshalText(text []byte) error { _ = "STUB: not implemented"; return nil }

func (d NullDecimal) MarshalText() (text []byte, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *NullDecimal) DecodeSpanner(value interface{}) error { _ = "STUB: not implemented"; return nil }

func (d NullDecimal) EncodeSpanner() (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d Decimal) Atan() Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) xatan() Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

func (d Decimal) satan() Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

var _sin = [...]Decimal{
	NewFromFloat(1.58962301576546568060e-10),
	NewFromFloat(-2.50507477628578072866e-8),
	NewFromFloat(2.75573136213857245213e-6),
	NewFromFloat(-1.98412698295895385996e-4),
	NewFromFloat(8.33333333332211858878e-3),
	NewFromFloat(-1.66666666666666307295e-1),
}

func (d Decimal) Sin() Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

var _cos = [...]Decimal{
	NewFromFloat(-1.13585365213876817300e-11),
	NewFromFloat(2.08757008419747316778e-9),
	NewFromFloat(-2.75573141792967388112e-7),
	NewFromFloat(2.48015872888517045348e-5),
	NewFromFloat(-1.38888888888730564116e-3),
	NewFromFloat(4.16666666666665929218e-2),
}

func (d Decimal) Cos() Decimal { _ = "STUB: not implemented"; return *new(Decimal) }

var _tanP = [...]Decimal{
	NewFromFloat(-1.30936939181383777646e+4),
	NewFromFloat(1.15351664838587416140e+6),
	NewFromFloat(-1.79565251976484877988e+7),
}
var _tanQ = [...]Decimal{
	NewFromFloat(1.00000000000000000000e+0),
	NewFromFloat(1.36812963470692954678e+4),
	NewFromFloat(-1.32089234440210967447e+6),
	NewFromFloat(2.50083801823357915839e+7),
	NewFromFloat(-5.38695755929454629881e+7),
}

func (d Decimal) Tan() Decimal { _ = "STUB: not implemented"; return *new(Decimal) }
