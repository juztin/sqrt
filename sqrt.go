package sqrt

import (
	"errors"
	"math/big"
)

var (
	q192 = new(big.Int).Lsh(big.NewInt(1), 192)
	ten  = big.NewInt(10)
)

func Pow10(decimals uint8) *big.Int {
	return new(big.Int).Exp(ten, big.NewInt(int64(decimals)), nil)
}

func RatToBigIntFloor(r *big.Rat) *big.Int {
	return new(big.Int).Quo(r.Num(), r.Denom())
}

func PriceX96(amount0, amount1 *big.Int, decimals0, decimals1 uint8) (*big.Int, error) {
	if amount0 == nil || amount1 == nil {
		return nil, errors.New("amounts cannot be nil")
	} else if amount0.Sign() <= 0 || amount1.Sign() <= 0 {
		return nil, errors.New("amounts must be positive")
	}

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
	numerator := new(big.Int).Mul(amount1, Pow10(decimals0))
	numerator.Lsh(numerator, 192)
	denominator := new(big.Int).Mul(amount0, Pow10(decimals1))
	priceX192 := new(big.Int).Quo(numerator, denominator)
	return new(big.Int).Sqrt(priceX192), nil
}

func PriceFrom(sqrtPriceX96 *big.Int, decimals0, decimals1 uint8) (*big.Rat, error) {
	if sqrtPriceX96 == nil {
		return nil, errors.New("sqrtPriceX96 cannot be nil")
	} else if sqrtPriceX96.Sign() <= 0 {
		return nil, errors.New("sqrtPriceX96 must be positive")
	}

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
	num := new(big.Int).Mul(sqrtPriceX96, sqrtPriceX96)
	num.Mul(num, Pow10(decimals1))
	den := new(big.Int).Mul(q192, Pow10(decimals0))
	return new(big.Rat).SetFrac(num, den), nil
}

func InversePriceFrom(sqrtPriceX96 *big.Int, decimals0, decimals1 uint8) (*big.Rat, error) {
	price, err := PriceFrom(sqrtPriceX96, decimals0, decimals1)
	if err != nil {
		return nil, err
	}
	return new(big.Rat).Inv(price), nil
}

func RatToDecimal(r *big.Rat, precision int) string {
	if r == nil {
		return ""
	}
	return r.FloatString(precision)
}

func Amount1FromAmount0(amount0 *big.Int, sqrtPriceX96 *big.Int, decimals0, decimals1 uint8) (*big.Int, error) {
	if amount0 == nil {
		return nil, errors.New("amount0 cannot be nil")
	} else if amount0.Sign() < 0 {
		return nil, errors.New("amount0 cannot be negative")
	}

	price, err := PriceFrom(sqrtPriceX96, decimals0, decimals1)
	if err != nil {
		return nil, err
	}
	display0 := new(big.Rat).SetFrac(amount0, Pow10(decimals0))
	display1 := new(big.Rat).Mul(display0, price)
	token1 := new(big.Rat).Mul(display1, new(big.Rat).SetInt(Pow10(decimals1)))
	return RatToBigIntFloor(token1), nil
}

func Amount0FromAmount1(amount1 *big.Int, sqrtPriceX96 *big.Int, decimals0, decimals1 uint8) (*big.Int, error) {
	if amount1 == nil {
		return nil, errors.New("amount1 cannot be nil")
	} else if amount1.Sign() < 0 {
		return nil, errors.New("amount1 cannot be negative")
	}

	inversePrice, err := InversePriceFrom(sqrtPriceX96, decimals0, decimals1)
	if err != nil {
		return nil, err
	}

	display1 := new(big.Rat).SetFrac(amount1, Pow10(decimals1))
	display0 := new(big.Rat).Mul(display1, inversePrice)
	token0 := new(big.Rat).Mul(display0, new(big.Rat).SetInt(Pow10(decimals0)))
	return RatToBigIntFloor(token0), nil
}
