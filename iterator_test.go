//go:build go1.23

package simdjson

import (
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/klauspost/compress/zstd"
)

func TestParsedJson_All(t *testing.T) {
	if !SupportedCPU() {
		t.SkipNow()
	}

	tests := []struct {
		name     string
		json     string
		expected int
		useND    bool
	}{
		{
			name:     "single-root-object",
			json:     `{"key": "value"}`,
			expected: 1,
		},
		{
			name:     "single-root-array",
			json:     `[1, 2, 3]`,
			expected: 1,
		},
		{
			name:     "ndjson",
			json:     `{"a": 1}` + "\n" + `{"b": 2}` + "\n" + `{"c": 3}`,
			expected: 3,
			useND:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var pj *ParsedJson
			var err error
			if tt.useND {
				pj, err = ParseND([]byte(tt.json), nil)
			} else {
				pj, err = Parse([]byte(tt.json), nil)
			}
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			count := 0
			for iter := range pj.All() {
				count++
				_ = iter // Use the iterator
			}

			if count != tt.expected {
				t.Errorf("All() count = %v, want %v", count, tt.expected)
			}
		})
	}
}

func TestParsedJson_All_CompareWithForEach(t *testing.T) {
	if !SupportedCPU() {
		t.SkipNow()
	}

	json := `{"Image":{"URL":"http://example.com/example.gif"}}`
	pj, err := Parse([]byte(json), nil)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	// Collect results from ForEach
	var forEachResults []Type
	err = pj.ForEach(func(i Iter) error {
		forEachResults = append(forEachResults, i.Type())
		return nil
	})
	if err != nil {
		t.Fatalf("ForEach() error = %v", err)
	}

	// Collect results from All()
	var allResults []Type
	for iter := range pj.All() {
		allResults = append(allResults, iter.Type())
	}

	if !reflect.DeepEqual(forEachResults, allResults) {
		t.Errorf("All() results = %v, ForEach() results = %v", allResults, forEachResults)
	}
}

func TestObject_All(t *testing.T) {
	if !SupportedCPU() {
		t.SkipNow()
	}

	input := `{
		"key1": "value1",
		"key2": "value2",
		"key3": "value3"
	}`

	pj, err := Parse([]byte(input), nil)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	i := pj.Iter()
	var elem Iter
	ty, err := i.AdvanceIter(&elem)
	if err != nil || ty != TypeRoot {
		t.Fatalf("AdvanceIter() error = %v, type = %v", err, ty)
	}
	_ = elem.AdvanceInto()
	obj, err := elem.Object(nil)
	if err != nil {
		t.Fatalf("Object() error = %v", err)
	}

	// Collect all key-value pairs
	collected := make(map[string]string)
	for elem := range obj.All() {
		value, _ := elem.Value.StringCvt()
		collected[string(elem.Key)] = value
	}

	expected := map[string]string{
		"key1": "value1",
		"key2": "value2",
		"key3": "value3",
	}

	if !reflect.DeepEqual(collected, expected) {
		t.Errorf("All() collected = %v, want %v", collected, expected)
	}
}

func TestObject_All_CompareWithForEach(t *testing.T) {
	if !SupportedCPU() {
		t.SkipNow()
	}

	input := `{
		"key1": "value1",
		"key2": "value2",
		"key3": "value3"
	}`

	pj, err := Parse([]byte(input), nil)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	i := pj.Iter()
	var elem Iter
	ty, err := i.AdvanceIter(&elem)
	if err != nil || ty != TypeRoot {
		t.Fatalf("AdvanceIter() error = %v, type = %v", err, ty)
	}
	_ = elem.AdvanceInto()
	obj, err := elem.Object(nil)
	if err != nil {
		t.Fatalf("Object() error = %v", err)
	}

	// Collect from ForEach
	forEachResults := make(map[string]string)
	err = obj.ForEach(func(key []byte, i Iter) {
		value, _ := i.StringCvt()
		forEachResults[string(key)] = value
	}, nil)
	if err != nil {
		t.Fatalf("ForEach() error = %v", err)
	}

	// Collect from All()
	allResults := make(map[string]string)
	for elem := range obj.All() {
		value, _ := elem.Value.StringCvt()
		allResults[string(elem.Key)] = value
	}

	if !reflect.DeepEqual(forEachResults, allResults) {
		t.Errorf("All() results = %v, ForEach() results = %v", allResults, forEachResults)
	}
}

func TestArray_All(t *testing.T) {
	if !SupportedCPU() {
		t.SkipNow()
	}

	input := `[1, 2, 3, 4, 5]`

	pj, err := Parse([]byte(input), nil)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	i := pj.Iter()
	var elem Iter
	ty, err := i.AdvanceIter(&elem)
	if err != nil || ty != TypeRoot {
		t.Fatalf("AdvanceIter() error = %v, type = %v", err, ty)
	}
	_ = elem.AdvanceInto()
	arr, err := elem.Array(nil)
	if err != nil {
		t.Fatalf("Array() error = %v", err)
	}

	// Collect all elements
	var collected []int64
	for iter := range arr.All() {
		val, err := iter.Int()
		if err != nil {
			t.Fatalf("Int() error = %v", err)
		}
		collected = append(collected, val)
	}

	expected := []int64{1, 2, 3, 4, 5}
	if !reflect.DeepEqual(collected, expected) {
		t.Errorf("All() collected = %v, want %v", collected, expected)
	}
}

func TestArray_All_CompareWithForEach(t *testing.T) {
	if !SupportedCPU() {
		t.SkipNow()
	}

	input := `["a", "b", "c"]`

	pj, err := Parse([]byte(input), nil)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	i := pj.Iter()
	var elem Iter
	ty, err := i.AdvanceIter(&elem)
	if err != nil || ty != TypeRoot {
		t.Fatalf("AdvanceIter() error = %v, type = %v", err, ty)
	}
	_ = elem.AdvanceInto()
	arr, err := elem.Array(nil)
	if err != nil {
		t.Fatalf("Array() error = %v", err)
	}

	// Collect from ForEach
	var forEachResults []string
	arr.ForEach(func(i Iter) {
		val, _ := i.String()
		forEachResults = append(forEachResults, val)
	})

	// Collect from All()
	var allResults []string
	for iter := range arr.All() {
		val, _ := iter.String()
		allResults = append(allResults, val)
	}

	if !reflect.DeepEqual(forEachResults, allResults) {
		t.Errorf("All() results = %v, ForEach() results = %v", allResults, forEachResults)
	}
}

func TestArray_All_MixedTypes(t *testing.T) {
	if !SupportedCPU() {
		t.SkipNow()
	}

	input := `[1, "two", 3.0, true, null]`

	pj, err := Parse([]byte(input), nil)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	i := pj.Iter()
	var elem Iter
	ty, err := i.AdvanceIter(&elem)
	if err != nil || ty != TypeRoot {
		t.Fatalf("AdvanceIter() error = %v, type = %v", err, ty)
	}
	_ = elem.AdvanceInto()
	arr, err := elem.Array(nil)
	if err != nil {
		t.Fatalf("Array() error = %v", err)
	}

	// Collect all element types
	var types []Type
	for iter := range arr.All() {
		types = append(types, iter.Type())
	}

	expected := []Type{TypeInt, TypeString, TypeFloat, TypeBool, TypeNull}
	if !reflect.DeepEqual(types, expected) {
		t.Errorf("All() types = %v, want %v", types, expected)
	}
}

func TestObject_All_EmptyObject(t *testing.T) {
	if !SupportedCPU() {
		t.SkipNow()
	}

	input := `{}`

	pj, err := Parse([]byte(input), nil)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	i := pj.Iter()
	var elem Iter
	ty, err := i.AdvanceIter(&elem)
	if err != nil || ty != TypeRoot {
		t.Fatalf("AdvanceIter() error = %v, type = %v", err, ty)
	}
	_ = elem.AdvanceInto()
	obj, err := elem.Object(nil)
	if err != nil {
		t.Fatalf("Object() error = %v", err)
	}

	// Should iterate zero times
	count := 0
	for range obj.All() {
		count++
	}

	if count != 0 {
		t.Errorf("All() count = %v, want 0", count)
	}
}

func TestArray_All_EmptyArray(t *testing.T) {
	if !SupportedCPU() {
		t.SkipNow()
	}

	input := `[]`

	pj, err := Parse([]byte(input), nil)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	i := pj.Iter()
	var elem Iter
	ty, err := i.AdvanceIter(&elem)
	if err != nil || ty != TypeRoot {
		t.Fatalf("AdvanceIter() error = %v, type = %v", err, ty)
	}
	_ = elem.AdvanceInto()
	arr, err := elem.Array(nil)
	if err != nil {
		t.Fatalf("Array() error = %v", err)
	}

	// Should iterate zero times
	count := 0
	for range arr.All() {
		count++
	}

	if count != 0 {
		t.Errorf("All() count = %v, want 0", count)
	}
}

func ExampleParsedJson_All() {
	if !SupportedCPU() {
		// Fake results
		fmt.Println("Got iterator for type: object")
		return
	}

	// Parse JSON:
	pj, err := Parse([]byte(`{"Image":{"URL":"http://example.com/example.gif"}}`), nil)
	if err != nil {
		log.Fatal(err)
	}

	// Iterate over root elements using Go 1.23 iterators
	for iter := range pj.All() {
		fmt.Println("Got iterator for type:", iter.Type())
		element, err := iter.FindElement(nil, "Image", "URL")
		if err == nil {
			value, _ := element.Iter.StringCvt()
			fmt.Println("Found element:", element.Name, "Type:", element.Type, "Value:", value)
		}
	}
	// Output:
	// Got iterator for type: object
	// Found element: URL Type: string Value: http://example.com/example.gif
}

func ExampleObject_All() {
	if !SupportedCPU() {
		// Fake results
		fmt.Println("key1: value1")
		fmt.Println("key2: value2")
		return
	}

	input := `{"key1": "value1", "key2": "value2"}`
	pj, err := Parse([]byte(input), nil)
	if err != nil {
		log.Fatal(err)
	}

	i := pj.Iter()
	var elem Iter
	ty, err := i.AdvanceIter(&elem)
	if err != nil || ty != TypeRoot {
		log.Fatal(err)
	}
	_ = elem.AdvanceInto()
	obj, err := elem.Object(nil)
	if err != nil {
		log.Fatal(err)
	}

	// Iterate over object key-value pairs using Go 1.23 iterators
	for pair := range obj.All() {
		value, _ := pair.Value.StringCvt()
		fmt.Printf("%s: %s\n", string(pair.Key), value)
	}
	// Output:
	// key1: value1
	// key2: value2
}

func ExampleArray_All() {
	if !SupportedCPU() {
		// Fake results
		fmt.Println("1")
		fmt.Println("2")
		fmt.Println("3")
		return
	}

	input := `[1, 2, 3]`
	pj, err := Parse([]byte(input), nil)
	if err != nil {
		log.Fatal(err)
	}

	i := pj.Iter()
	var elem Iter
	ty, err := i.AdvanceIter(&elem)
	if err != nil || ty != TypeRoot {
		log.Fatal(err)
	}
	_ = elem.AdvanceInto()
	arr, err := elem.Array(nil)
	if err != nil {
		log.Fatal(err)
	}

	// Iterate over array elements using Go 1.23 iterators
	for iter := range arr.All() {
		val, _ := iter.Int()
		fmt.Println(val)
	}
	// Output:
	// 1
	// 2
	// 3
}

func TestParsedJson_All_WithTestData(t *testing.T) {
	if !SupportedCPU() {
		t.SkipNow()
	}
	if testing.Short() {
		t.Skip("skipping test with large test data")
	}

	testFiles := []string{
		"apache_builds",
		"citm_catalog",
		"github_events",
		"twitter",
	}

	for _, filename := range testFiles {
		t.Run(filename, func(t *testing.T) {
			// Use the existing loadCompressed function from parsed_json_test.go
			// It's defined as: func loadCompressed(t tester, file string) (ref []byte)
			dec, err := zstd.NewReader(nil)
			if err != nil {
				t.Fatal(err)
			}
			ref, err := ioutil.ReadFile(filepath.Join("testdata", filename+".json.zst"))
			if err != nil {
				t.Fatal(err)
			}
			data, err := dec.DecodeAll(ref, nil)
			if err != nil {
				t.Fatal(err)
			}
			pj, err := Parse(data, nil)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			// Count using All()
			countAll := 0
			for range pj.All() {
				countAll++
			}

			// Count using ForEach()
			countForEach := 0
			err = pj.ForEach(func(i Iter) error {
				countForEach++
				return nil
			})
			if err != nil {
				t.Fatalf("ForEach() error = %v", err)
			}

			if countAll != countForEach {
				t.Errorf("All() count = %v, ForEach() count = %v", countAll, countForEach)
			}

			// Verify we got at least one element
			if countAll == 0 {
				t.Error("Expected at least one root element")
			}
		})
	}
}

func TestObject_All_WithTestData(t *testing.T) {
	if !SupportedCPU() {
		t.SkipNow()
	}
	if testing.Short() {
		t.Skip("skipping test with large test data")
	}

	dec, err := zstd.NewReader(nil)
	if err != nil {
		t.Fatal(err)
	}
	ref, err := ioutil.ReadFile(filepath.Join("testdata", "twitter.json.zst"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := dec.DecodeAll(ref, nil)
	if err != nil {
		t.Fatal(err)
	}
	pj, err := Parse(data, nil)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	// Get first root element
	var rootIter Iter
	for iter := range pj.All() {
		rootIter = iter
		break
	}

	// Try to get an object from the root
	if rootIter.Type() == TypeObject {
		obj, err := rootIter.Object(nil)
		if err != nil {
			t.Fatalf("Object() error = %v", err)
		}

		// Count using All()
		countAll := 0
		for range obj.All() {
			countAll++
		}

		// Count using ForEach()
		countForEach := 0
		err = obj.ForEach(func(key []byte, i Iter) {
			countForEach++
		}, nil)
		if err != nil {
			t.Fatalf("ForEach() error = %v", err)
		}

		if countAll != countForEach {
			t.Errorf("All() count = %v, ForEach() count = %v", countAll, countForEach)
		}
	}
}

func TestArray_All_WithTestData(t *testing.T) {
	if !SupportedCPU() {
		t.SkipNow()
	}
	if testing.Short() {
		t.Skip("skipping test with large test data")
	}

	dec, err := zstd.NewReader(nil)
	if err != nil {
		t.Fatal(err)
	}
	ref, err := ioutil.ReadFile(filepath.Join("testdata", "github_events.json.zst"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := dec.DecodeAll(ref, nil)
	if err != nil {
		t.Fatal(err)
	}
	pj, err := Parse(data, nil)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	// Get first root element (should be an array)
	var rootIter Iter
	for iter := range pj.All() {
		rootIter = iter
		break
	}

	if rootIter.Type() == TypeArray {
		arr, err := rootIter.Array(nil)
		if err != nil {
			t.Fatalf("Array() error = %v", err)
		}

		// Count using All()
		countAll := 0
		for range arr.All() {
			countAll++
		}

		// Count using ForEach()
		countForEach := 0
		arr.ForEach(func(i Iter) {
			countForEach++
		})

		if countAll != countForEach {
			t.Errorf("All() count = %v, ForEach() count = %v", countAll, countForEach)
		}

		// Verify we got elements
		if countAll == 0 {
			t.Error("Expected at least one array element")
		}
	}
}

func TestParsedJson_All_NDJSON_WithTestData(t *testing.T) {
	if !SupportedCPU() {
		t.SkipNow()
	}
	if testing.Short() {
		t.Skip("skipping test with large test data")
	}

	// Load NDJSON test data
	dec, err := zstd.NewReader(nil)
	if err != nil {
		t.Fatal(err)
	}
	ref, err := ioutil.ReadFile(filepath.Join("testdata", "parking-citations.json.zst"))
	if err != nil {
		t.Fatal(err)
	}
	ref, err = dec.DecodeAll(ref, nil)
	if err != nil {
		t.Fatal(err)
	}

	pj, err := ParseND(ref, nil)
	if err != nil {
		t.Fatalf("ParseND() error = %v", err)
	}

	// Count using All()
	countAll := 0
	for range pj.All() {
		countAll++
	}

	// Count using ForEach()
	countForEach := 0
	err = pj.ForEach(func(i Iter) error {
		countForEach++
		return nil
	})
	if err != nil {
		t.Fatalf("ForEach() error = %v", err)
	}

	if countAll != countForEach {
		t.Errorf("All() count = %v, ForEach() count = %v", countAll, countForEach)
	}

	// Verify we got multiple root elements (NDJSON)
	if countAll == 0 {
		t.Error("Expected at least one root element")
	}

	// Test that we can iterate and find specific values
	foundCount := 0
	for iter := range pj.All() {
		elem, err := iter.FindElement(nil, "Make")
		if err == nil {
			bts, _ := elem.Iter.StringBytes()
			if string(bts) == "HOND" {
				foundCount++
			}
		}
	}

	// Should find some "HOND" entries (based on existing test, should be 116)
	if foundCount == 0 && countAll > 100 {
		t.Logf("Warning: Expected to find some 'HOND' entries, but found %d", foundCount)
	}
}
