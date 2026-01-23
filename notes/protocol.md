# Protocols/Formats
RFC: request for comment
HTML is a type of protocol -> RFC ID = 1866?
URI (Uniform Resource Identifier (URL?)) -> RFC ID = 3986
HTTP - Hypertext Transfer Protocol -> RFC ID = 2616
JSON - JavaScript Object Notation -> RFC ID = 7159
-> has attributes: values which map nicely to maps

Go provides packages that help encoding and decoding
Encode: Go object -> other format
Decode: get it into Golang structures or maps or something

"net/http" -> web communication protocol
-> http.Get(www.google.com)

"net" -> TCP/IP and socket programming
-> net.Dial("tcp", "uci.edu:80")  ->  net.Dial(domain, port)

## JSON exmaple
Go struct
p1 := Person(
    name: "Dan",
    level: "elite"
)
JSON object -> similar but everything is a string
{"name": "Dan", "level": "elite"}

JSON details
All Unicode -> everything is human-readable, normal characters
Fairly compact representation (wihtout being compressed, binary). Smallest being human-readable
types can be combined recursively -> levels to this ish (structs of structs of structs)

JSON Marshalling -> generate JSON from a Go object

import "encoding/json"
bytearr, err := json.Marshal(p1) -> bytearr = array of runes that represents json)

JSON Unmarshalling -> JSON to Go object
bytearray -> Golang object

var p2 Person -> uninitialized Person
err := json.Unmarshal(bytearray, &p2)
-> Go object passed must have same attributes. "Field names must match"

## File access
Linear access, not random access
Basic operations:
Open - get handle for access
Read - read bytes into []byte "slice of bytes"
Write - write []byte into file
Close - release handle
Seek = move read/write head

"io/ioutil" -> basics
dat, e := ioutil.ReadFile("test.txt") -> gets ALL content
dat -> []byte

WriteFile(file, dat, 0777) -> universally open permission
myBytes = "Hello, world"
err := ioutil.WriteFile("output.txt", myBytes, 0777)

"os" -> more precise methods. More control
os.Open() -> opens a file, returns a "file descriptor", struct?
os.Close()
os.Read() -> can control the amount read. If you pass a byte array with len 10 it'll read that much from the file. 
os.Write() -> Will write as much as it can to fill the passed byte array

f, err := os.Open("yuh.txt") -> f is a file handle
barr := make([]byte, 10)
nb, err := f.Read(barr) -> number of bytes. Read head moves. Call it again and it'll grab the next 10 and fill the byte array with those. 
nb normally returns however big the byte array is unless there's only a few bytes left and doesn't fill up the barr in that iteration. 
f.Close()

f, err := os.Create("outfile.txt")
bslice := []byte[1, 2, 3}
nb, err := f.Write(bslice)
nb, err := f.WriteString("Hi") -> string instead of bytes. 

