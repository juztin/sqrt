package sqrt

import (
	"math"
	"math/big"
)

var q96 = new(big.Float).SetInt(new(big.Int).Lsh(big.NewInt(1), 96))

func float() *big.Float {
	return new(big.Float).SetPrec(256)
}

func PriceX96(amount0, amount1 *big.Int) *big.Int {
	// Square Root X96 price from two tokens:
	//                         _____________
	//                        ╱ token¹
	//     sqrtPriceX96 =    ╱  ────── × 2⁹⁶
	//                     ╲╱   token⁰
	//
	//
	//                    token¹
	//                P = ──────
	//                    token⁰
	//
	//                     _____
	//     sqrtPriceX96 = √P×2⁹⁶
	//
	//ratio := new(big.Int).Quo(amount1, amount0)
	//p := new(big.Int).Sqrt(ratio)
	//p.Mul(p, q96)

	t0 := float().SetInt(amount0)
	t1 := float().SetInt(amount1)
	ratio := float().Quo(t1, t0)

	p := float().Sqrt(ratio)
	p.Mul(p, q96)

	sqrt := new(big.Int)
	p.Int(sqrt)
	return sqrt
}

func PriceFrom(sqrtPriceX96 *big.Int, decimals0, decimals1 int) *big.Float {
	// Raw price from sqrtPriceX96:
	//
	//         ⎛ sqrtPriceX96 ⎞²
	//     P = ⎜ ──────────── ⎟
	//         ⎝      2⁹⁶     ⎠
	//
	//
	// Expanded:
	//
	//         sqrtPriceX96²
	//     P = ────────────
	//             2¹⁹²
	//
	// Accounting for token decimals (human price):
	//
	//         ⎛ sqrtPriceX96 ⎞²     10ᵗᵒᵏᵉⁿᴰᵉᶜⁱᵐᵃˡˢ⁰
	//     P = ⎜ ──────────── ⎟   ✕  ────────────────
	//         ⎝      2⁹⁶     ⎠      10ᵗᵒᵏᵉⁿᴰᵉᶜⁱᵐᵃˡˢ¹
	//

	p := float().Quo(float().SetInt(sqrtPriceX96), q96)
	p.Mul(p, p)
	p.Mul(p, float().SetFloat64(math.Pow(10, float64(decimals0-decimals1))))
	return p
}

func InversePriceFrom(sqrtPriceX96 *big.Int, decimals0, decimals1 int) *big.Float {
	p := PriceFrom(sqrtPriceX96, decimals0, decimals1)
	inverse := p.Quo(big.NewFloat(1), p)
	return inverse
}

func Inverse(sqrtPriceX96 *big.Float, decimals0, decimals1 int) *big.Float {
	inverse := big.NewFloat(1)
	inverse.Quo(inverse, sqrtPriceX96)
	inverse.Mul(inverse, float().SetFloat64(math.Pow(10, float64(decimals0-decimals1))))
	return inverse
}

func Token0AmountForPrice(amount1 *big.Int, price *big.Float, decimals0, decimals1 int) *big.Int {
	amount0 := new(big.Int)
	f := float().SetInt(amount1)
	ratio := float().Mul(f, price)
	ratio.Quo(f, ratio)
	ratio.Mul(ratio, float().SetFloat64(math.Pow(10, float64(decimals0))))
	ratio.Int(amount0)
	return amount0
}

func Token1AmountForPrice(amount0 *big.Int, price *big.Float, decimals0, decimals1 int) *big.Int {
	amount1 := new(big.Int)
	ratio := float().Quo(float().SetInt(amount0), price)
	ratio.Quo(ratio, float().SetFloat64(math.Pow(10, float64(decimals0-decimals1))))
	ratio.Int(amount1)
	return amount1
}
