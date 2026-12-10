package a2l

import "errors"

// required is a parameter a keyword must have, and whether it was read.
type required struct {
	name string
	set  bool
}

// missing returns the error for a block that ends before the parameters
// its keyword requires were read. It names the first parameter that is
// missing, and the block by its first parameter if that is a text, which
// is the name of the object for most keywords.
func missing(end string, first string, parameters ...required) error {
	for i, p := range parameters {
		if p.set {
			continue
		}
		if i == 0 || first == "" {
			return errors.New("unexpected " + end + ": " + p.name + " is missing")
		}
		return errors.New("unexpected " + end + " of " + first + ": " + p.name + " is missing")
	}
	return errors.New("unexpected " + end)
}
