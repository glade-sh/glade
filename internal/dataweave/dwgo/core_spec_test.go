package dwgo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/dataweave"
)

// Examples follow the DataWeave 2 Core and Strings references and operator guide.
func TestCoreSpecExamples(t *testing.T) {
	for _, tc := range []struct{ name, header, body, want string }{
		{"groupByArray", "", `["a","b","c"] groupBy (item, index) -> index`, `{"2":["c"],"1":["b"],"0":["a"]}`},
		{"groupByKey", "", `[{name:"Foo",language:"Java"},{name:"Bar",language:"Scala"},{name:"FooBar",language:"Java"}] groupBy $.language`, `{"Scala":[{"name":"Bar","language":"Scala"}],"Java":[{"name":"Foo","language":"Java"},{"name":"FooBar","language":"Java"}]}`},
		{"groupByConstant", `var menu = {items:[{id:"internal"},{label:"Move Left"},{label:"Move Right"},{label:"Move Up"},{label:"Move Down"}]}`, `menu.items.*label groupBy "myLabels"`, `{"myLabels":["Move Left","Move Right","Move Up","Move Down"]}`},
		{"groupByText", "", `"hello world!" groupBy (not isEmpty($ find /[aeiou]/))`, `{"false":"hll wrld!","true":"eoo"}`},
		{"groupByObject", "", `{"a":"b","c":"d"} groupBy upper($)`, `{"D":{"c":"d"},"B":{"a":"b"}}`},
		{"groupByPrefix", "", `dw::Core::groupBy(["a","b","c"], (item,index) -> index)`, `{"2":["c"],"1":["b"],"0":["a"]}`},
		{"groupByNull", "", `groupBy(null, (item,index) -> index)`, `null`},
		{"filterObjectValue", "", `{"a":"apple","b":"banana"} filterObject ((value) -> value == "apple")`, `{"a":"apple"}`},
		{"filterObjectKey", "", `{"letter1":"a","letter2":"b","id":1} filterObject ((value,key) -> key startsWith "letter")`, `{"letter1":"a","letter2":"b"}`},
		{"filterObjectIndex", "", `filterObject({"1":"a","2":"b","3":"c"}, (value,key,index) -> index < 1)`, `{"1":"a"}`},
		{"subtractArray", "", `{"a": [0,1,1,2] -- [1,2]}`, `{"a":[0]}`},
		{"subtractPairs", "", `{"hello":"world","name":"DW","hello":"there"} -- {"hello":"world"}`, `{"name":"DW","hello":"there"}`},
		{"subtractNames", "", `{"yes":"no","good":"bad","old":"new"} -- ["yes","old"]`, `{"good":"bad"}`},
		{"subtractKeys", "", `{"hello":"world","name":"DW"} -- ["hello" as Key]`, `{"name":"DW"}`},
		{"subtractNull", "", `null -- ["a"]`, `null`},
		{"rangeDescending", "", `{"myRange":5 to 1}`, `{"myRange":[5,4,3,2,1]}`},
		{"prepend", "", `[1 >> [2], [1] >> [2,3]]`, `[[1,2],[[1],2,3]]`},
		{"append", "", `[[1] << 2, [1,2] << [1,2,3]]`, `[[1,2],[1,2,[1,2,3]]]`},
		{"flatMap", "", `[[3,5],[0.9,5.5]] flatMap (value,index) -> value`, `[3,5,0.9,5.5]`},
		{"flatMapScalarItem", "", `[[3,5],0.9] flatMap (value) -> if (value is Array) value else [value]`, `[3,5,0.9]`},
		{"typeOf", "", `[typeOf("A b"),typeOf([1,2]),typeOf(34),typeOf(true),typeOf({a:5})]`, `["String","Array","Number","Boolean","Object"]`},
		{"typeOfType", "", `typeOf("A b") is Type`, `true`},
		{"keysOf", "", `{"keysOf":keysOf({"a":true,"b":1})}`, `{"keysOf":["a","b"]}`},
		{"keyType", "", `[keysOf({a:1})[0] is Key, namesOf({a:1})[0] is String]`, `[true,true]`},
		{"keySelect", `var obj = {a:true,b:1}`, `obj[keysOf(obj)[1]]`, `1`},
		{"namesOf", "", `{"namesOf":namesOf({"a":true,"b":1})}`, `{"namesOf":["a","b"]}`},
		{"valuesOf", "", `{"valuesOf":valuesOf({a:true,b:1})}`, `{"valuesOf":[true,1]}`},
		{"entriesOf", `var myVar = read('<xml attr="x"><a>true</a><b>1</b></xml>', 'application/xml')`, `{"entriesOf":entriesOf(myVar)}`, `{"entriesOf":[{"key":"xml","value":{"a":"true","b":"1"},"attributes":{"attr":"x"}}]}`},
		{"pow", "", `[(2 pow 3),(3 pow 2),(7 pow 3),pow(2,-3)]`, `[8,9,343,0.125]`},
		{"sqrt", "", `[sqrt(4),sqrt(25),sqrt(100)]`, `[2,5,10]`},
		{"isNumeric", `import isNumeric from dw::core::Strings`, `[isNumeric(null),isNumeric(""),isNumeric("  "),isNumeric("123"),isNumeric("१२३"),isNumeric("12 3"),isNumeric("ab2c"),isNumeric("12-3"),isNumeric("12.3"),isNumeric("-123"),isNumeric("+123")]`, `[false,false,false,true,true,false,false,false,false,false,false]`},
		{"isInteger", "", `[isInteger(1),isInteger(2.0),isInteger(2.2),isInteger("1")]`, `[true,true,false,true]`},
		{"isDecimal", "", `[isDecimal(1.1),isDecimal(1),isDecimal("1.1")]`, `[true,false,true]`},
		{"isEven", "", `{"isEven":[isEven(0),isEven(1),isEven(1+1)]}`, `{"isEven":[true,false,true]}`},
		{"isOdd", "", `{"isOdd":[isOdd(0),isOdd(1),isOdd(2+2)]}`, `{"isOdd":[false,true,false]}`},
		{"unzip", "", `unzip([[0,"a"],[1,"b"],[2,"c"],[3,"d"]])`, `[[0,1,2,3],["a","b","c","d"]]`},
		{"unzipRagged", "", `unzip([[0,"a"],[1,"a","foo"],[2],[3,"a"]])`, `[[0,1,2,3]]`},
		{"daysBetween", "", `{days:daysBetween('2016-10-01T23:57:59-03:00','2017-10-01T23:57:59-03:00'),reverse:daysBetween(|2017-10-01|,|2016-10-01|)}`, `{"days":365,"reverse":-365}`},
		{"isLeapYear", "", `[isLeapYear(|2016-10-01T23:57:59|),isLeapYear(|2017-10-01T23:57:59|),isLeapYear(|2016-10-01|),isLeapYear(|2017-10-01|),isLeapYear(|2016-10-01T23:57:59-03:00|)]`, `[true,false,true,false,true]`},
		{"distinctBy", "", `[0,1,2,3,3,2,1,4] distinctBy (value) -> {"unique": value}`, `[0,1,2,3,4]`},
		{"distinctByObject", "", `{a:"b",a:"b",A:"b",a:"B"} distinctBy (value) -> {"unique":value}`, `{"a":"b","a":"B"}`},
		{"findArray", "", `["Bond","James","Bond"] find "Bond"`, `[0,2]`},
		{"findText", "", `"aabccdbce" find "a"`, `[0,1]`},
		{"findRegex", "", `"I heart DataWeave" find /\w*ea\w*(\b)/`, `[[2,7],[8,17]]`},
		{"indexOf", "", `[["a","b","c","d"] indexOf "c",["x","w","x"] indexOf "c",["a","b","c","c"] indexOf "c"]`, `[2,-1,2]`},
		{"lastIndexOf", "", `["abcd" lastIndexOf "c","xyz" lastIndexOf "c","abcdc" lastIndexOf "c"]`, `[2,-1,4]`},
		{"maxBy", "", `[{"a":1},{"a":3},{"a":2}] maxBy ((item) -> item.a)`, `{"a":3}`},
		{"minBy", "", `[{"a":1},{"a":2},{"a":3}] minBy (item) -> item.a`, `{"a":1}`},
		{"pluck", "", `{"a":"b","c":"d"} pluck (value,key,index) -> {(index):{(value):key}}`, `[{"0":{"b":"a"}},{"1":{"d":"c"}}]`},
		{"onNull", "", `{"onNull":[] reduce ((item,accumulator) -> item ++ accumulator) then ((result) -> sizeOf(result)) onNull "Empty Text"}`, `{"onNull":"Empty Text"}`},
		{"then", "", `{"chainResult":["mariano","de Achaval"] reduce ((item,accumulator) -> item ++ accumulator) then ((result) -> sizeOf(result))}`, `{"chainResult":17}`},
		{"replace", "", `["123-456-7890" replace /.*-/ with(""),"abc123def" replace /[b13e]/ with("-")]`, `["7890","a-c-2-d-f"]`},
		{"with", "", `{"ssn":"987-65-4321" replace /[0-9]/ with("x")}`, `{"ssn":"xxx-xx-xxxx"}`},
		{"binariesModule", `import * from dw::core::Binaries`, `[toBase64("DataWeave" as Binary),fromBase64("RGF0YVdlYXZl") as String]`, `["RGF0YVdlYXZl","DataWeave"]`},
		{"zip", "", `[0,1] zip ["a","b"]`, `[[0,"a"],[1,"b"]]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := runCoreSpec(tc.header, tc.body)
			if err != nil {
				t.Fatal(err)
			}
			var compact bytes.Buffer
			if err := json.Compact(&compact, result.Data); err != nil {
				t.Fatal(err)
			}
			if compact.String() != tc.want {
				t.Fatalf("got %s, want %s", compact.String(), tc.want)
			}
		})
	}
}

func TestCoreSpecGeneratedValues(t *testing.T) {
	t.Run("now", func(t *testing.T) {
		before := time.Now().Truncate(time.Second)
		result, err := runCoreSpec("", `{nowCalled: now(), nowCalledSpecificTimeZone: now() >> "America/New_York"}`)
		if err != nil {
			t.Fatal(err)
		}
		var stamps map[string]string
		if err := json.Unmarshal(result.Data, &stamps); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"nowCalled", "nowCalledSpecificTimeZone"} {
			stamp, err := time.Parse(time.RFC3339Nano, stamps[name])
			if err != nil || stamp.Before(before) || stamp.After(time.Now()) {
				t.Errorf("%s = %q, expected a current DateTime", name, stamps[name])
			}
		}
		local, err := time.Parse(time.RFC3339Nano, stamps["nowCalledSpecificTimeZone"])
		location, zoneErr := time.LoadLocation("America/New_York")
		if err == nil && zoneErr == nil {
			_, got := local.Zone()
			_, want := local.In(location).Zone()
			if got != want {
				t.Errorf("New York offset = %d, want %d", got, want)
			}
		}
	})
	t.Run("uuid", func(t *testing.T) {
		result, err := runCoreSpec("", `uuid()`)
		if err != nil {
			t.Fatal(err)
		}
		if !regexp.MustCompile(`^"[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}"$`).Match(result.Data) {
			t.Fatalf("invalid UUID v4: %s", result.Data)
		}
	})
	for _, tc := range []struct{ name, body string }{
		{"random", `{price: random() * 1000}`},
		{"randomInt", `{price: randomInt(1000)}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := runCoreSpec("", tc.body)
			if err != nil {
				t.Fatal(err)
			}
			var prices map[string]float64
			if err := json.Unmarshal(result.Data, &prices); err != nil {
				t.Fatal(err)
			}
			price, ok := prices["price"]
			if !ok || price < 0 || price >= 1000 || tc.name == "randomInt" && math.Trunc(price) != price {
				t.Fatalf("invalid %s output: %s", tc.name, result.Data)
			}
		})
	}
}

// A Key coerces to a String wherever a String is expected; only typeOf and is
// see the Key type.
func TestCoreSpecKeyCoercesToString(t *testing.T) {
	for _, tc := range []struct{ name, header, body, want string }{
		{"concat", "", `("ab" as Key) ++ "c"`, `"abc"`},
		{"concatRight", "", `"c" ++ ("ab" as Key)`, `"cab"`},
		{"sizeOf", "", `sizeOf("ab" as Key)`, `2`},
		{"contains", "", `("ab" as Key) contains "a"`, `true`},
		{"containsPrefix", "", `contains("ab" as Key, "b")`, `true`},
		{"splitBy", "", `("a,b" as Key) splitBy ","`, `["a","b"]`},
		{"match", "", `("ab" as Key) match /a(b)/`, `["ab","b"]`},
		{"scan", "", `("ab" as Key) scan /b/`, `[["b"]]`},
		{"find", "", `("aba" as Key) find "a"`, `[0,2]`},
		{"castNumber", "", `("12" as Key) as Number`, `12`},
		{"stringsModule", `import isNumeric from dw::core::Strings`, `isNumeric("12" as Key)`, `true`},
		{"pluckKey", "", `{"a":1} pluck ($$ ++ "x")`, `["ax"]`},
		{"keysOf", "", `keysOf({"ab":1}) map sizeOf($)`, `[2]`},
		{"entriesOfKey", "", `entriesOf({"a":1})[0].key ++ "!"`, `"a!"`},
		{"groupByKey", "", `{"a":1} groupBy ($$ ++ "!")`, `{"a!":{"a":1}}`},
		{"indexKey", "", `("ab" as Key)[0]`, `"a"`},
		{"indexKeysOf", "", `keysOf({"ab":1})[0][1]`, `"b"`},
		{"sliceKey", "", `("ab" as Key)[0 to 0]`, `"a"`},
		{"orderByKey", "", `["b","a"] orderBy ($ as Key)`, `["a","b"]`},
		{"orderByKeysOf", "", `keysOf({"b":1,"a":2}) orderBy $`, `["a","b"]`},
		{"orderByPluckKey", "", `({"b":1,"a":2} pluck $$) orderBy $`, `["a","b"]`},
		{"filterKey", "", `("ab" as Key) filter ($ == "a")`, `"a"`},
		{"reduceKey", "", `("ab" as Key) reduce ($$ ++ $)`, `"ab"`},
		{"groupByKeyText", "", `("ab" as Key) groupBy $`, `{"a":"a","b":"b"}`},
		{"replaceKeyCallback", "", `"ab" replace "a" with ("x" as Key)`, `"xb"`},
		{"typeOfKey", "", `typeOf("ab" as Key)`, `"Key"`},
		{"isKey", "", `("ab" as Key) is Key`, `true`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := runCoreSpec(tc.header, tc.body)
			if err != nil {
				t.Fatal(err)
			}
			var compact bytes.Buffer
			if err := json.Compact(&compact, result.Data); err != nil {
				t.Fatal(err)
			}
			if compact.String() != tc.want {
				t.Fatalf("got %s, want %s", compact.String(), tc.want)
			}
		})
	}
}

// Type errors stay ordinary script errors: catchable in Apex and in try.
func TestCoreSpecExecutionErrors(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"flatMapScalar", `[[3,5],0.9] flatMap $`},
		{"shiftZoneUnknown", `|2020-01-01T00:00:00Z| >> "Nowhere/Bogus"`},
		{"shiftZoneLocal", `|2020-01-01T00:00:00Z| >> "Local"`},
		{"shiftZoneEmpty", `|2020-01-01T00:00:00Z| >> ""`},
		{"shiftZoneNotTemporal", `1 >> "UTC"`},
		{"groupByScalar", `1 groupBy $`},
		{"filterObjectScalar", `1 filterObject $`},
		{"pluckScalar", `1 pluck $`},
		{"distinctByScalar", `1 distinctBy $`},
		{"appendScalar", `1 << 2`},
		{"removeScalar", `1 -- 2`},
		{"removeObjectKeyType", `{a:1} -- [1]`},
		{"removeObjectScalar", `{a:1} -- 1`},
		{"replaceCallbackNotString", `"a" replace "a" with 1`},
		{"keysOfScalar", `keysOf(1)`},
		{"daysBetweenScalar", `daysBetween(1, 2)`},
		{"zipScalar", `1 zip 2`},
		{"unzipScalar", `unzip(1)`},
		{"unzipRowScalar", `unzip([1])`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := runCoreSpec("", tc.body)
			var engine *dataweave.EngineError
			if !errors.As(err, &engine) || engine.Type != "DataWeaveExecutionError" || len(result.Data) != 0 {
				t.Fatalf("got %q and %v, want DataWeaveExecutionError", result.Data, err)
			}
		})
	}
	t.Run("isNumericScalar", func(t *testing.T) {
		result, err := runCoreSpec("import isNumeric from dw::core::Strings", `isNumeric(1)`)
		var engine *dataweave.EngineError
		if !errors.As(err, &engine) || engine.Type != "DataWeaveExecutionError" || len(result.Data) != 0 {
			t.Fatalf("got %q and %v, want DataWeaveExecutionError", result.Data, err)
		}
	})
	t.Run("flatMapScalarInTry", func(t *testing.T) {
		result, err := runCoreSpec("import try from dw::Runtime\nvar r = try(() -> [[3,5],0.9] flatMap $)",
			`{success: r.success, kind: r.error.kind, message: r.error.message}`)
		if err != nil {
			t.Fatal(err)
		}
		var compact bytes.Buffer
		if err := json.Compact(&compact, result.Data); err != nil {
			t.Fatal(err)
		}
		want := `{"success":false,"kind":"EvaluationError","message":"flatMap callback must return an array"}`
		if compact.String() != want {
			t.Fatalf("got %s, want %s", compact.String(), want)
		}
	})
}

func TestCoreSpecUnsupported(t *testing.T) {
	for _, tc := range []struct{ name, header, body string }{
		{"evaluateCompatibilityFlag", "", `evaluateCompatibilityFlag("com.mulesoft.dw.xml_reader.honourMixedContentStructure")`},
		{"logDebug", "", `logDebug("prefix", 42)`},
		{"logError", "", `logError("prefix", 42)`},
		{"logInfo", "", `logInfo("prefix", 42)`},
		{"logWarn", "", `logWarn("prefix", 42)`},
		{"logWith", "", `logWith("Info", "prefix", 42)`},
		{"readUrl", "", `readUrl("classpath://myFile.json", "application/json")`},
		{"xsiType", `ns acme http://acme.com`, `{user @((xsiType("user", acme))): {name:"Peter",lastName:"Parker"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := runCoreSpec(tc.header, tc.body)
			var engine *dataweave.EngineError
			if !errors.As(err, &engine) || engine.Type != "UnsupportedFeature" || len(result.Data) != 0 {
				t.Fatalf("got %q and %v, want UnsupportedFeature", result.Data, err)
			}
		})
	}
}

func runCoreSpec(header, body string) (dataweave.Result, error) {
	return Execute(context.Background(), dataweave.Request{
		Source: "%dw 2.0\n" + header + "\noutput application/json indent=false\n---\n" + body, APIVersion: "67.0",
	})
}
