# Pointers and memory

Very similar to C, with * for dereferencing and signaling a pointer. And & operator being the "address of" operator

new() creates variables initialized to zero
RETURNS A POINTER
ptr := new(int)
*ptr = 3 -> value of the pointer is 3

## Garbage Collection
Keeps track of pointers and what variables are in use. If unused they'll be garbage collected. 
Go is unique because it's a compiled language with a garbage collector
Compiler determines which vars go to stack vs heap


