package sepmeta

import (
	"reflect"
	"testing"

	"github.com/stellar/go-stellar-sdk/xdr"
)

func udtType(name string) xdr.ScSpecTypeDef {
	return xdr.ScSpecTypeDef{Type: xdr.ScSpecTypeScSpecTypeUdt, Udt: &xdr.ScSpecTypeUdt{Name: name}}
}

func TestTypeRefsFindsUDTsInsideEveryContainer(t *testing.T) {
	u32 := xdr.ScSpecTypeDef{Type: xdr.ScSpecTypeScSpecTypeU32}
	tests := []struct {
		name string
		in   xdr.ScSpecTypeDef
		want []string
	}{
		{"scalar has none", u32, nil},
		{"bare udt", udtType("Price"), []string{"Price"}},
		{"udt with empty name is ignored", udtType(""), nil},
		{"option", xdr.ScSpecTypeDef{Type: xdr.ScSpecTypeScSpecTypeOption, Option: &xdr.ScSpecTypeOption{ValueType: udtType("A")}}, []string{"A"}},
		{"result ok then error", xdr.ScSpecTypeDef{Type: xdr.ScSpecTypeScSpecTypeResult, Result: &xdr.ScSpecTypeResult{OkType: udtType("Ok"), ErrorType: udtType("Err")}}, []string{"Ok", "Err"}},
		{"vec", xdr.ScSpecTypeDef{Type: xdr.ScSpecTypeScSpecTypeVec, Vec: &xdr.ScSpecTypeVec{ElementType: udtType("E")}}, []string{"E"}},
		{"map key then value", xdr.ScSpecTypeDef{Type: xdr.ScSpecTypeScSpecTypeMap, Map: &xdr.ScSpecTypeMap{KeyType: udtType("K"), ValueType: udtType("V")}}, []string{"K", "V"}},
		{"tuple in order", xdr.ScSpecTypeDef{Type: xdr.ScSpecTypeScSpecTypeTuple, Tuple: &xdr.ScSpecTypeTuple{ValueTypes: []xdr.ScSpecTypeDef{udtType("X"), u32, udtType("Y")}}}, []string{"X", "Y"}},
		{"nested option of vec", xdr.ScSpecTypeDef{Type: xdr.ScSpecTypeScSpecTypeOption, Option: &xdr.ScSpecTypeOption{ValueType: xdr.ScSpecTypeDef{Type: xdr.ScSpecTypeScSpecTypeVec, Vec: &xdr.ScSpecTypeVec{ElementType: udtType("Deep")}}}}, []string{"Deep"}},
		{"container with nil body is ignored", xdr.ScSpecTypeDef{Type: xdr.ScSpecTypeScSpecTypeVec}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := typeRefs(tt.in); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("typeRefs = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUDTTableIndexesEveryKindByName(t *testing.T) {
	spec := []xdr.ScSpecEntry{
		{Kind: xdr.ScSpecEntryKindScSpecEntryUdtStructV0, UdtStructV0: &xdr.ScSpecUdtStructV0{Name: "Point", Fields: []xdr.ScSpecUdtStructFieldV0{{Name: "x", Type: xdr.ScSpecTypeDef{Type: xdr.ScSpecTypeScSpecTypeI128}}}}},
		{Kind: xdr.ScSpecEntryKindScSpecEntryUdtUnionV0, UdtUnionV0: &xdr.ScSpecUdtUnionV0{Name: "Shape", Cases: []xdr.ScSpecUdtUnionCaseV0{
			{Kind: xdr.ScSpecUdtUnionCaseV0KindScSpecUdtUnionCaseVoidV0, VoidCase: &xdr.ScSpecUdtUnionCaseVoidV0{Name: "Empty"}},
			{Kind: xdr.ScSpecUdtUnionCaseV0KindScSpecUdtUnionCaseTupleV0, TupleCase: &xdr.ScSpecUdtUnionCaseTupleV0{Name: "At", Type: []xdr.ScSpecTypeDef{udtType("Point")}}},
		}}},
		{Kind: xdr.ScSpecEntryKindScSpecEntryUdtEnumV0, UdtEnumV0: &xdr.ScSpecUdtEnumV0{Name: "Color", Cases: []xdr.ScSpecUdtEnumCaseV0{{Name: "Red", Value: 1}}}},
		{Kind: xdr.ScSpecEntryKindScSpecEntryUdtErrorEnumV0, UdtErrorEnumV0: &xdr.ScSpecUdtErrorEnumV0{Name: "Err", Cases: []xdr.ScSpecUdtErrorEnumCaseV0{{Name: "Bad", Value: 7}}}},
		{Kind: xdr.ScSpecEntryKindScSpecEntryUdtStructV0}, // nil body: skipped, never a panic
	}
	got := UDTTable(spec)
	want := TypeTable{
		"Point": {Name: "Point", Kind: UDTKindStruct, Fields: []StructField{{Name: "x", Type: "i128"}}},
		"Shape": {Name: "Shape", Kind: UDTKindUnion, Cases: []UnionCase{{Name: "Empty", Types: []string{}}, {Name: "At", Types: []string{"udt:Point"}}}},
		"Color": {Name: "Color", Kind: UDTKindEnum, Enums: []EnumCase{{Name: "Red", Value: 1}}},
		"Err":   {Name: "Err", Kind: UDTKindErrorEnum, Enums: []EnumCase{{Name: "Bad", Value: 7}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("UDTTable =\n%+v\nwant\n%+v", got, want)
	}
}
