package dev

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/suger-131997/govite"
)

type SimpleProps struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type AllPrimitiveProps struct {
	S   string  `json:"s"`
	I   int     `json:"i"`
	I8  int8    `json:"i8"`
	I16 int16   `json:"i16"`
	I32 int32   `json:"i32"`
	I64 int64   `json:"i64"`
	U   uint    `json:"u"`
	U8  uint8   `json:"u8"`
	U16 uint16  `json:"u16"`
	U32 uint32  `json:"u32"`
	U64 uint64  `json:"u64"`
	F32 float32 `json:"f32"`
	F64 float64 `json:"f64"`
	B   bool    `json:"b"`
}

type SliceProps struct {
	Tags   []string `json:"tags"`
	Scores []int    `json:"scores"`
}

type MapProps struct {
	Meta map[string]int `json:"meta"`
}

type NestedChild struct {
	Value string `json:"value"`
}

type NestedProps struct {
	Child NestedChild `json:"child"`
}

type AnonStructProps struct {
	Info struct {
		X int `json:"x"`
	} `json:"info"`
}

type WithTimeProps struct {
	CreatedAt time.Time `json:"createdAt"`
}

type WithInterfaceProps struct {
	Data any `json:"data"`
}

type WithUnexportedProps struct {
	Public  string `json:"public"`
	private string //nolint:unused
}

type NoTagProps struct {
	Name  string
	Value int
}

type PartialTagProps struct {
	Name  string `json:"name"`
	Value int
}

type NestedSliceProps struct {
	Items []NestedChild `json:"items"`
}

type MapOfStructProps struct {
	Users map[string]NestedChild `json:"users"`
}

type ArrayProps struct {
	Fixed [3]int `json:"fixed"`
}

type JsonIgnoreProps struct {
	Name   string `json:"name"`
	Secret string `json:"-"`
	Age    int    `json:"age"`
}

type JsonOmitemptyProps struct {
	Name  string `json:",omitempty"`
	Value int    `json:"value,omitempty"`
}

type SliceOfPointersProps struct {
	Items []*NestedChild `json:"items"`
	Names []*string      `json:"names"`
}

type PointerProps struct {
	Name     *string      `json:"name"`
	Age      *int         `json:"age"`
	Child    *NestedChild `json:"child"`
	Tags     *[]string    `json:"tags"`
	Required string       `json:"required"`
}

func TestNewEntryPointGenerator(t *testing.T) {
	t.Run("invalid root component template returns an error", func(t *testing.T) {
		_, err := newEntryPointGenerator(t.TempDir(), `{{ .Broken `)
		if err == nil {
			t.Fatal("newEntryPointGenerator() error = nil, want error")
		}
	})
}

func TestEntryPointGeneratorGenerate(t *testing.T) {
	t.Run("golden file", func(t *testing.T) {
		workdir := t.TempDir()
		g, err := newEntryPointGenerator(workdir, defaultRootComponentTmpl)
		if err != nil {
			t.Fatalf("newEntryPointGenerator() error = %v", err)
		}

		if err := g.Generate("pages/index.tsx"); err != nil {
			t.Fatalf("Generate() error = %v", err)
		}

		got, err := os.ReadFile(filepath.Join(workdir, "pages/index.tsx"))
		if err != nil {
			t.Fatalf("failed to read generated file: %v", err)
		}

		want, err := os.ReadFile(filepath.Join("testdata", "entry_point_generator_generate", "pages_index.tsx"))
		if err != nil {
			t.Fatalf("failed to read want file: %v", err)
		}

		if diff := cmp.Diff(string(want), string(got)); diff != "" {
			t.Fatalf("(-want +got)\n%s", diff)
		}
	})

	t.Run("duplicate entry point returns an error", func(t *testing.T) {
		g, err := newEntryPointGenerator(t.TempDir(), defaultRootComponentTmpl)
		if err != nil {
			t.Fatalf("newEntryPointGenerator() error = %v", err)
		}
		if err := g.Generate("pages/index.tsx"); err != nil {
			t.Fatalf("Generate() error = %v", err)
		}

		if err := g.Generate("pages/index.tsx"); err == nil {
			t.Fatal("Generate() with a duplicate entry point error = nil, want error")
		}
	})
}

func TestEntryPointGeneratorGenerateConfig(t *testing.T) {
	// t.Chdir で作業ディレクトリを移動する前に、パッケージディレクトリ相対の golden file を読んでおく。
	wantTmpl, err := os.ReadFile(filepath.Join("testdata", "entry_point_generator_generate_config", "entries.gen.json"))
	if err != nil {
		t.Fatalf("failed to read want file: %v", err)
	}

	workdir := t.TempDir()
	g, err := newEntryPointGenerator(workdir, defaultRootComponentTmpl)
	if err != nil {
		t.Fatalf("newEntryPointGenerator() error = %v", err)
	}
	if err := g.Generate("pages/index.tsx"); err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	// GenerateConfig はカレントディレクトリに書き出すため、テスト用の一時ディレクトリに移動する。
	t.Chdir(t.TempDir())

	if err := g.GenerateConfig(); err != nil {
		t.Fatalf("GenerateConfig() error = %v", err)
	}

	got, err := os.ReadFile("entries.gen.json")
	if err != nil {
		t.Fatalf("failed to read entries.gen.json: %v", err)
	}

	// golden file 中の workdir は t.TempDir() ごとに変わる絶対パスなので、
	// プレースホルダーを実際の workdir に置き換えてから比較する。
	want := strings.ReplaceAll(string(wantTmpl), "{{WORKDIR}}", workdir)

	if diff := cmp.Diff(want, string(got)); diff != "" {
		t.Fatalf("(-want +got)\n%s", diff)
	}
}

func TestGeneratePropsTypeDef(t *testing.T) {
	tests := []struct {
		name     string
		types    []reflect.Type
		wantFile string
	}{
		{
			"simple struct",
			[]reflect.Type{reflect.TypeFor[SimpleProps]()},
			"01_simple_struct.d.ts",
		},
		{
			"all primitives",
			[]reflect.Type{reflect.TypeFor[AllPrimitiveProps]()},
			"02_all_primitives.d.ts",
		},
		{
			"slice fields",
			[]reflect.Type{reflect.TypeFor[SliceProps]()},
			"03_slice_fields.d.ts",
		},
		{
			"array field",
			[]reflect.Type{reflect.TypeFor[ArrayProps]()},
			"04_array_field.d.ts",
		},
		{
			"map field",
			[]reflect.Type{reflect.TypeFor[MapProps]()},
			"05_map_field.d.ts",
		},
		{
			"nested struct",
			[]reflect.Type{reflect.TypeFor[NestedProps]()},
			"06_nested_struct.d.ts",
		},
		{
			"anonymous struct field",
			[]reflect.Type{reflect.TypeFor[AnonStructProps]()},
			"07_anonymous_struct_field.d.ts",
		},
		{
			"time.Time maps to string",
			[]reflect.Type{reflect.TypeFor[WithTimeProps]()},
			"08_time_maps_to_string.d.ts",
		},
		{
			"interface maps to any",
			[]reflect.Type{reflect.TypeFor[WithInterfaceProps]()},
			"09_interface_maps_to_any.d.ts",
		},
		{
			"unexported fields are skipped",
			[]reflect.Type{reflect.TypeFor[WithUnexportedProps]()},
			"10_unexported_fields_skipped.d.ts",
		},
		{
			"no json tags uses field name",
			[]reflect.Type{reflect.TypeFor[NoTagProps]()},
			"11_no_json_tags.d.ts",
		},
		{
			"partial json tags",
			[]reflect.Type{reflect.TypeFor[PartialTagProps]()},
			"12_partial_json_tags.d.ts",
		},
		{
			"slice of structs",
			[]reflect.Type{reflect.TypeFor[NestedSliceProps]()},
			"13_slice_of_structs.d.ts",
		},
		{
			"map of structs",
			[]reflect.Type{reflect.TypeFor[MapOfStructProps]()},
			"14_map_of_structs.d.ts",
		},
		{
			"multiple types",
			[]reflect.Type{
				reflect.TypeFor[SimpleProps](),
				reflect.TypeFor[SliceProps](),
			},
			"15_multiple_types.d.ts",
		},
		{
			"shared nested type is emitted once",
			[]reflect.Type{
				reflect.TypeFor[NestedProps](),
				reflect.TypeFor[NestedSliceProps](),
			},
			"16_shared_nested_type.d.ts",
		},
		{
			"pointer fields",
			[]reflect.Type{reflect.TypeFor[PointerProps]()},
			"17_pointer_fields.d.ts",
		},
		{
			"json:- fields are skipped",
			[]reflect.Type{reflect.TypeFor[JsonIgnoreProps]()},
			"18_json_ignore.d.ts",
		},
		{
			"json omitempty without name uses field name",
			[]reflect.Type{reflect.TypeFor[JsonOmitemptyProps]()},
			"19_json_omitempty.d.ts",
		},
		{
			"slice of pointers wraps union in parens",
			[]reflect.Type{reflect.TypeFor[SliceOfPointersProps]()},
			"20_slice_of_pointers.d.ts",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join("testdata", "generate_props_type_def", tt.wantFile))
			if err != nil {
				t.Fatalf("failed to read want file: %v", err)
			}

			got := generatePropsTypeDef(tt.types)
			if diff := cmp.Diff(string(want), string(got)); diff != "" {
				t.Fatalf("(-want +got)\n%s", diff)
			}
		})
	}
}

func TestPropsTypeDefGeneratorGenerate(t *testing.T) {
	t.Run("props type in a subpackage uses types.<pkg>.gen.d.ts", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "gen", "types")

		g := newPropsTypeDefGenerator(dir)
		g.RegisterPropsType(reflect.TypeFor[SimpleProps]())

		if err := g.Generate(); err != nil {
			t.Fatalf("Generate() error = %v", err)
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("failed to read dir: %v", err)
		}
		if len(entries) != 1 || entries[0].Name() != "types.dev.gen.d.ts" {
			t.Fatalf("dir entries = %v, want exactly [types.dev.gen.d.ts]", entries)
		}

		got, err := os.ReadFile(filepath.Join(dir, "types.dev.gen.d.ts"))
		if err != nil {
			t.Fatalf("failed to read generated file: %v", err)
		}

		// SimpleProps に対する出力は TestGeneratePropsTypeDef の "simple struct" ケースと同一のため、
		// その golden file を再利用する。
		want, err := os.ReadFile(filepath.Join("testdata", "generate_props_type_def", "01_simple_struct.d.ts"))
		if err != nil {
			t.Fatalf("failed to read want file: %v", err)
		}

		if diff := cmp.Diff(string(want), string(got)); diff != "" {
			t.Fatalf("(-want +got)\n%s", diff)
		}
	})

	t.Run("props type in the module root package uses types.gen.d.ts", func(t *testing.T) {
		dir := t.TempDir()

		g := newPropsTypeDefGenerator(dir)
		g.RegisterPropsType(reflect.TypeFor[govite.MetaTag]())

		if err := g.Generate(); err != nil {
			t.Fatalf("Generate() error = %v", err)
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("failed to read dir: %v", err)
		}
		if len(entries) != 1 || entries[0].Name() != "types.gen.d.ts" {
			t.Fatalf("dir entries = %v, want exactly [types.gen.d.ts]", entries)
		}
	})
}
