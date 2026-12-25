package zeuscore

import (
 "errors"
 "math/big"
 "regexp"
)

var ErrArithmetic = errors.New("invalid arithmetic input")
var decimalOperand = regexp.MustCompile(`^[+-]?[0-9]{1,18}(\.[0-9]{1,9})?$`)

type ArithmeticStep struct {
 Operation string
 Operand string
}

// Calculate applies explicit operations in order, using exact rational arithmetic.
// Natural language interpretation is separate; no generated code is executed.
func Calculate(initial string, steps []ArithmeticStep) (string,error) {
 if !decimalOperand.MatchString(initial) || len(steps)==0 || len(steps)>32 {
  return "",ErrArithmetic
 }
 value,ok:=new(big.Rat).SetString(initial)
 if !ok { return "",ErrArithmetic }
 for _,step:=range steps {
  if !decimalOperand.MatchString(step.Operand) { return "",ErrArithmetic }
  operand,ok:=new(big.Rat).SetString(step.Operand)
  if !ok { return "",ErrArithmetic }
  switch step.Operation {
  case "add": value.Add(value,operand)
  case "subtract": value.Sub(value,operand)
  case "multiply": value.Mul(value,operand)
  case "divide":
   if operand.Sign()==0 { return "",ErrArithmetic }
   value.Quo(value,operand)
  default: return "",ErrArithmetic
  }
  if value.Num().BitLen()>2048 || value.Denom().BitLen()>2048 { return "",ErrArithmetic }
 }
 return value.RatString(),nil
}
