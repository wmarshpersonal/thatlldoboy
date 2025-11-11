package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/goccy/go-yaml"
)

func main() {
	// flags
	var (
		unprefixedFilePath string
		prefixedFilePath   string
		outputFilePath     string
		templateFilePath   *string
		addrOpDefsPath     *string
		aluOpDefsPath      *string
		dataOpDefsPath     *string
		iduOpDefsPath      *string
		miscOpDefsPath     *string
	)
	flag.Func("unprefixed", "unprefixed opcode operations YAML (required)", func(s string) (err error) {
		unprefixedFilePath, err = filepath.Abs(s)
		return
	})
	flag.Func("prefixed", "prefixed opcode operations YAML (required)", func(s string) (err error) {
		prefixedFilePath, err = filepath.Abs(s)
		return
	})
	flag.Func("output", "path to write generated code (required)", func(s string) (err error) {
		outputFilePath, err = filepath.Abs(s)
		return
	})
	templateFilePath = flag.String("template", "../microcode/step.tmpl", "path to code template file")
	addrOpDefsPath = flag.String("addr", "../microcode/addr.godef", "path to addr op code defs")
	aluOpDefsPath = flag.String("alu", "../microcode/alu.godef", "path to ALU op code defs")
	dataOpDefsPath = flag.String("data", "../microcode/data.godef", "path to data op code defs")
	iduOpDefsPath = flag.String("idu", "../microcode/idu.godef", "path to IDU op code defs")
	miscOpDefsPath = flag.String("misc", "../microcode/misc.godef", "path to misc op code defs")
	flag.Parse()

	if unprefixedFilePath == "" || prefixedFilePath == "" || outputFilePath == "" {
		flag.Usage()
		os.Exit(1)
	}

	slog.Info("paths",
		slog.String("unprefixed file", unprefixedFilePath),
		slog.String("prefixed file", prefixedFilePath),
		slog.String("output file", outputFilePath),
		slog.String("addr op defs file", *addrOpDefsPath),
		slog.String("ALU op defs file", *aluOpDefsPath),
		slog.String("data op defs file", *dataOpDefsPath),
		slog.String("idu op defs file", *iduOpDefsPath),
		slog.String("misc op defs file", *miscOpDefsPath),
	)

	// parse the op source code files into ASTs
	addrOpFuncs, err := parseCommentBlocksFile(*addrOpDefsPath)
	if err != nil {
		log.Fatalf("error parsing addr ops code file: %s", err)
	}
	aluOpFuncs, err := parseCommentBlocksFile(*aluOpDefsPath)
	if err != nil {
		log.Fatalf("error parsing ALU ops code file: %s", err)
	}
	dataOpFuncs, err := parseCommentBlocksFile(*dataOpDefsPath)
	if err != nil {
		log.Fatalf("error parsing data ops code file: %s", err)
	}
	iduOpFuncs, err := parseCommentBlocksFile(*iduOpDefsPath)
	if err != nil {
		log.Fatalf("error parsing IDU ops code file: %s", err)
	}
	miscOpFuncs, err := parseCommentBlocksFile(*miscOpDefsPath)
	if err != nil {
		log.Fatalf("error parsing misc ops code file: %s", err)
	}

	// generate opcode implementation switch cases from defs in YAMLs
	var cases bytes.Buffer
	unprefixed, err := loadOpYAML(unprefixedFilePath)
	if err != nil {
		log.Fatalf("error parsing unprefixed ops: %s", err)
	}
	prefixed, err := loadOpYAML(prefixedFilePath)
	if err != nil {
		log.Fatalf("error parsing prefixed ops: %s", err)
	}

	err = writeOpCaseStatements(&cases, unprefixed, false /* prefixed */, aluOpFuncs, addrOpFuncs, dataOpFuncs, iduOpFuncs, miscOpFuncs)
	if err != nil {
		log.Fatalf("error writing unprefixed op case statements: %s", err)
	}
	err = writeOpCaseStatements(&cases, prefixed, true /* prefixed */, aluOpFuncs, addrOpFuncs, dataOpFuncs, iduOpFuncs, miscOpFuncs)
	if err != nil {
		log.Fatalf("error writing prefixed op case statements: %s", err)
	}

	// output generated go file from template and cases
	var output bytes.Buffer
	t, err := template.ParseFiles(*templateFilePath)
	if err != nil {
		log.Fatalf("error parsing template: %s", err)
	}
	if err := t.Execute(&output, struct {
		Args  string
		Cases string
	}{
		Args:  strings.Join(os.Args, " "),
		Cases: cases.String(),
	}); err != nil {
		log.Fatalf("error executing template: %s", err)
	}

	// format code
	formatted, err := format.Source(output.Bytes())
	if err != nil {
		log.Fatalf("error formatting output: %s", err)
	}

	// write final output file
	outFile, err := os.Create(outputFilePath)
	if err != nil {
		log.Fatalf("error creating output file: %s", err)
	}
	defer outFile.Close()
	defer outFile.Sync()
	_, err = fmt.Fprint(outFile, string(formatted))
	if err != nil {
		log.Fatalf("error writing to output file: %s", err)
	}
}

type OpStep struct {
	Addr string
	ALU  string
	Data string
	IDU  string
	Misc string
}
type OpDef struct {
	Name  string
	Code  int
	Steps []OpStep
}

func loadOpYAML(filename string) (defs []OpDef, err error) {
	var bytes []byte
	bytes, err = os.ReadFile(filename)
	if err != nil {
		return
	}
	err = yaml.Unmarshal(bytes, &defs)
	return
}

func parseCommentBlocksFile(filename string) (map[string]*ast.FuncDecl, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	slog.Info("source file read",
		slog.String("package", file.Name.Name),
	)

	// read in the comment map and associated functions
	cmap := ast.NewCommentMap(fset, file, file.Comments)
	opFuncs, err := readFuncBlocks(cmap)
	if err != nil {
		log.Fatalf("error processing comments group: %s", err)
		return nil, fmt.Errorf("error processing comments group: %w", err)
	}

	return opFuncs, nil
}

func readFuncBlocks(cmap ast.CommentMap) (map[string]*ast.FuncDecl, error) {
	m := map[string]*ast.FuncDecl{}
	for node := range cmap {
		if len(cmap[node]) != 1 {
			return nil, errors.New("expected exactly 1 node in comment map")
		}
		if f, ok := node.(*ast.FuncDecl); !ok {
			return nil, errors.New("expected only function declarations in comment map")
		} else {
			nodeName := strings.TrimRight(cmap[node][0].Text(), "\n ")
			if _, ok := m[nodeName]; ok {
				return nil, fmt.Errorf("duplicate entry %s", nodeName)
			}
			m[nodeName] = f
		}
	}
	return m, nil
}

func writeOpCaseStatements(w io.Writer, defs []OpDef, prefixed bool, aluOpFuncs, addrOpFuncs, dataOpFuncs, iduOpFuncs, miscOpFuncs map[string]*ast.FuncDecl) error {
	fset := token.NewFileSet()
	for _, op := range defs {
		fmt.Fprintf(w, "// %s\n", op.Name)
		for stepN, step := range op.Steps {
			prefix := 0x00
			if prefixed {
				prefix = 0xCB
			}
			fmt.Fprintf(w, "case 0x%02X_%02X_%02X:\n", prefix, op.Code, stepN)

			if step.ALU != "" {
				err := writeOpCode(w, fset, aluOpFuncs, step.ALU)
				if err != nil {
					return err
				}
			}
			if step.Addr != "" {
				err := writeOpCode(w, fset, addrOpFuncs, step.Addr)
				if err != nil {
					return err
				}
			}
			if step.Data != "" {
				err := writeOpCode(w, fset, dataOpFuncs, step.Data)
				if err != nil {
					return err
				}
			}
			if step.Misc != "" {
				err := writeOpCode(w, fset, miscOpFuncs, step.Misc)
				if err != nil {
					return err
				}
			}
			if step.IDU != "" {
				err := writeOpCode(w, fset, iduOpFuncs, step.IDU)
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func writeOpCode(w io.Writer, fset *token.FileSet, opFuncs map[string]*ast.FuncDecl, funcName string) error {
	var buf bytes.Buffer
	decl, ok := opFuncs[funcName]
	if !ok {
		return fmt.Errorf("no op func for %s", funcName)
	}
	if err := printer.Fprint(&buf, fset, decl.Body); err != nil {
		return err
	}
	s := buf.String()
	s = strings.TrimPrefix(s, "{")
	s = strings.TrimSuffix(s, "}")

	// emit without empty lines
	for scanner := bufio.NewScanner(bytes.NewReader([]byte(s))); scanner.Scan(); {
		s := strings.Trim(scanner.Text(), "\n")
		if s != "" {
			fmt.Fprintln(w, s)
		}
	}

	return nil
}
