//go:build go1.23

package simdjson

import "iter"

// All returns an iterator over all root elements in the parsed JSON.
// For NDJSON, this will iterate over each line. For regular JSON, this will iterate over the single root element.
func (pj *ParsedJson) All() iter.Seq[Iter] {
	return func(yield func(Iter) bool) {
		i := Iter{tape: *pj}
		var elem Iter
		for {
			t, err := i.AdvanceIter(&elem)
			if err != nil || t != TypeRoot {
				return
			}
			elem.AdvanceInto()
			if !yield(elem) {
				return
			}
		}
	}
}

// ObjectElement represents a key-value pair in a JSON object.
type ObjectElement struct {
	// Key is the object key name
	Key []byte
	// Value is the iterator for the value
	Value Iter
}

// All returns an iterator over all key-value pairs in the object.
func (o *Object) All() iter.Seq[ObjectElement] {
	return func(yield func(ObjectElement) bool) {
		tmp := o.tape.Iter()
		tmp.off = o.off
		for {
			typ := tmp.Advance()

			// We want name and at least one value.
			if typ != TypeString || tmp.off+1 >= len(tmp.tape.Tape) {
				if typ == TypeNone {
					return
				}
				return
			}
			// Advance must be string or end of object
			offset := tmp.cur
			length := tmp.tape.Tape[tmp.off]
			// Read name
			name, err := tmp.tape.stringByteAt(offset, length)
			if err != nil {
				return
			}

			t := tmp.Advance()
			if t == TypeNone {
				return
			}

			if !yield(ObjectElement{
				Key:   name,
				Value: tmp,
			}) {
				return
			}
		}
	}
}

// All returns an iterator over all elements in the array.
func (a *Array) All() iter.Seq[Iter] {
	return func(yield func(Iter) bool) {
		i := a.Iter()
		for {
			t := i.Advance()
			if t == TypeNone {
				return
			}
			// Make a copy of the iterator to yield
			iterCopy := i
			if !yield(iterCopy) {
				return
			}
		}
	}
}
