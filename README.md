# Q16 Fixed-Point Arithmetic Library

## Overview
This project provides a **Q16.16 fixed-point arithmetic library** implemented in Go. It offers a lightweight alternative to floating-point numbers for deterministic calculations, especially useful in embedded systems and graphics where performance and reproducibility matter.

## Features
- `Fixed` type representing a signed 32-bit Q16.16 value.
- Conversions: `FromInt`, `FromFloat32`, `FromFloat64`, `FromDuration`, the `Float32` / `Float64` / `Int` methods, and decimal formatting via `Format` / `String`.
- Basic arithmetic: `Mul` and `Div` functions (addition and subtraction use the native operators on the `Fixed` type).
- Mathematical helpers: trigonometric functions (`Sin`, `Cos`, `Tan`, `Atan`), `Exp`, `Log`, `Log2`, `Log10`, `Pow`, `Sqrt`, degree/radian conversion (`DegToRad`, `RadToDeg`), rounding (`Floor`, `Ceil`, `Round`, `Trunc`), and sign handling (`Sign`, `Abs`).
- Utility helpers: `DivMod`, `Clamp`, `Min`, `Max`, `Map`, `Wrap`.
- Comprehensive unit tests covering all operations.

## Installation
```sh
go get github.com/nobonobo/q16
```

## Usage Example
```go
package main

import (
    "fmt"

    "github.com/nobonobo/q16"
)

func main() {
    a := q16.FromFloat64(1.5) // convert float64 to Fixed
    b := q16.FromFloat64(2.0)
    c := q16.Mul(a, b)        // multiply Fixed numbers
    fmt.Printf("Result: %f\n", c.Float64())
}
```

## Running Tests
```sh
go test ./...
```
All tests should pass, confirming the correctness of the fixed-point operations.

## License
MIT License — see the `LICENSE` file for details.
