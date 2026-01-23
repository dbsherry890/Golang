# Composite Data Types
Aggregation of other data types

## Arrays
Fixed length. Series of a specific type
Array Literal - pre-defined with values
var x [5]int = [5]{1, 2, 3, 4, 5}
elipses (...) is a keyword for length
x := [...]int{1, 2, 3, 4} -> will expand to 4 "infers length"

#### iterating through an array
for i, v range x {
    fmt.Printf(etc etc)
}

## Slices
Can change size
"window" on an underlying array. Every slice points to an array. Slice points to entire array (same len and cap) when initialize as a 'slice literal' -> sli := []int{1, 2, 3} 
variable size up to the array size
Pointer -> indicates start of slice
Length -> no. of elements in slice
Capacity -> maximum num of elements til you hit end of array

make() -> creates slice and array
-- can make other things too
make(type, len) -> length == cap
make(type, len, cap)
sli = make([]int, 10, 15) -> slice of ints can hold 10 items but can grow to 15 since array is 15
append() add 1 or more elems to end of array. Increasing size of array if necessary, even if it grows bigger than array. 

## Map (dict)
Hash table
var idMap map[string]int -> key is string, value is int
idMap = make(map[string]int) -> initialized to 0
Map literal: 
idMap := map[string]int {
    "joe": 123
}
delete(idMap, "joe") -> deletion
id, p := idMap["joe"] -> 'two value assignment'
-> p is bool. True if key exists in map
len(idMap) -> how many key/value pairs are in map

Iteration:
for key, val := range idMap {
    fmt.Println(key, val)
}

** Maps are passed by reference into functions ** Similar to slices. 
Trying to access a key that doesn't exist returns 0 value


## Struct (short for structure)
Group related items together (python object?)
type struct Person {
    name string   -> each property is a 'field'
    addr string
    phone string
}
var p1 Person

Accessing fields: -> dot notation
p1.name = "joe" -> assignment
x = p1.address

Initialization:
new() -> initializes to zero
p1 := new(Person)
Struct literal:
p1 := Person(
    name: "joe",
    addr: "arden falls",
    phone: "911"
)


