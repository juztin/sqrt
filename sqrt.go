package sqrt

import (
	"errors"
	"math/big"
)

var (
	//q96  = new(big.Int).Lsh(big.NewInt(1), 96)
	q192 = new(big.Int).Lsh(big.NewInt(1), 192)
	ten  = big.NewInt(10)
)

func Pow10(decimals uint8) *big.Int {
	return new(big.Int).Exp(ten, big.NewInt(int64(decimals)), nil)
}

func RatToBigIntFloor(r *big.Rat) *big.Int {
	return new(big.Int).Quo(r.Num(), r.Denom())
}

func RatToDecimal(r *big.Rat, precision int) string {
	if r == nil {
		return ""
	}
	return r.FloatString(precision)
}

func HumanToRaw(amount *big.Rat, decimals uint8) *big.Int {
	raw := new(big.Rat).Mul(amount, new(big.Rat).SetInt(Pow10(decimals)))
	return RatToBigIntFloor(raw)
}

func RawToHuman(amount *big.Int, decimals uint8) *big.Rat {
	return new(big.Rat).SetFrac(amount, Pow10(decimals))
}

func PriceX96(amount0, amount1 *big.Int) (*big.Int, error) {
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
	// -----------------------------------------------------
	// sqrtPriceX96 = sqrt(amount1 / amount0) * 2^96
	// sqrtPriceX96 = sqrt((amount1 << 192) / amount0)
	num := new(big.Int).Lsh(new(big.Int).Set(amount1), 192)
	x := new(big.Int).Quo(num, amount0)

	return new(big.Int).Sqrt(x), nil
}

func PriceX96Human(amount0, amount1 *big.Rat, decimals0, decimals1 uint8) (*big.Int, error) {
	if amount0 == nil || amount1 == nil {
		return nil, errors.New("amounts cannot be nil")
	} else if amount0.Sign() <= 0 || amount1.Sign() <= 0 {
		return nil, errors.New("amounts must be positive")
	}

	raw0 := HumanToRaw(amount0, decimals0)
	raw1 := HumanToRaw(amount1, decimals1)

	return PriceX96(raw0, raw1)
}

func Price(sqrtPriceX96 *big.Int) (*big.Rat, error) {
	if sqrtPriceX96 == nil {
		return nil, errors.New("sqrtPriceX96 cannot be nil")
	} else if sqrtPriceX96.Sign() <= 0 {
		return nil, errors.New("sqrtPriceX96 must be positive")
	}

	num := new(big.Int).Mul(sqrtPriceX96, sqrtPriceX96)
	return new(big.Rat).SetFrac(num, q192), nil
}

func PriceHuman(sqrtPriceX96 *big.Int, decimals0, decimals1 uint8) (*big.Rat, error) {
	price, err := Price(sqrtPriceX96)
	if err != nil {
		return nil, err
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
	// ---------------------------------------------------
	// humanPrice = price * 10^decimals0 / 10^decimals1
	scale := new(big.Rat).SetFrac(Pow10(decimals0), Pow10(decimals1))

	return new(big.Rat).Mul(price, scale), nil
}

func InversePrice(sqrtPriceX96 *big.Int) (*big.Rat, error) {
	price, err := Price(sqrtPriceX96)
	if err != nil {
		return nil, err
	}

	return new(big.Rat).Inv(price), nil
}

func InversePriceHuman(sqrtPriceX96 *big.Int, decimals0, decimals1 uint8) (*big.Rat, error) {
	price, err := PriceHuman(sqrtPriceX96, decimals0, decimals1)
	if err != nil {
		return nil, err
	}

	return new(big.Rat).Inv(price), nil
}

func Amount1FromAmount0(amount0 *big.Int, sqrtPriceX96 *big.Int) (*big.Int, error) {
	if amount0 == nil {
		return nil, errors.New("amount0 cannot be nil")
	} else if amount0.Sign() < 0 {
		return nil, errors.New("amount0 cannot be negative")
	}

	price, err := Price(sqrtPriceX96)
	if err != nil {
		return nil, err
	}

	amount1 := new(big.Rat).Mul(new(big.Rat).SetInt(amount0), price)
	return RatToBigIntFloor(amount1), nil
}

func Amount0FromAmount1(amount1 *big.Int, sqrtPriceX96 *big.Int) (*big.Int, error) {
	if amount1 == nil {
		return nil, errors.New("amount1 cannot be nil")
	} else if amount1.Sign() < 0 {
		return nil, errors.New("amount1 cannot be negative")
	}

	price, err := Price(sqrtPriceX96)
	if err != nil {
		return nil, err
	}

	amount0 := new(big.Rat).Quo(new(big.Rat).SetInt(amount1), price)
	return RatToBigIntFloor(amount0), nil
}

func Amount1FromAmount0Human(amount0 *big.Rat, sqrtPriceX96 *big.Int, decimals0, decimals1 uint8) (*big.Rat, error) {
	price, err := PriceHuman(sqrtPriceX96, decimals0, decimals1)
	if err != nil {
		return nil, err
	}

	return new(big.Rat).Mul(amount0, price), nil
}

func Amount0FromAmount1Human(amount1 *big.Rat, sqrtPriceX96 *big.Int, decimals0, decimals1 uint8) (*big.Rat, error) {
	price, err := PriceHuman(sqrtPriceX96, decimals0, decimals1)
	if err != nil {
		return nil, err
	}

	return new(big.Rat).Quo(amount1, price), nil
}
