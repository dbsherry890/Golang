# variables in Go

var x int -> keyword name type

Declare many on same line
var x, y int

Integer
Floating Point (uses special hardware since it's harder than Integer math)
Strings - Byte (character) sequences

Aliases can provide clarity
type Celsius float64 -> for application about temperatures
var temp Celsius

type IDnum int -> for database application
var pid IDnum

## Initializing
Initializing in the declaration
var x int = 100
var x = 100 -> infers type

Initializing after declaration
var x int
x = 100

Unititialized vars have zero type
int will be 0
string will be empty string ""

x := 100 -> declares and assigns x
This only works inside a function? 

## Type Conversions
T() operation
var y int16 = 2
var x int32;
x = int32(y) -> turns y into int32

## Constants
iota: generate a set of related but distinct constants e.g. property which has distinct possibilities
Just like an enum. Starts with 1. 
type Grades int
const (
  A Grades = iota
  B
  C
  D
  F
)
