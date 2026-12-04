package main

import (
	"fmt"
	"strings"

	"github.com/bcosso/sqlparserproject"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
func main() {

	sql := "select field1, field2 from table01 where field3 = 1 or (field4 > 5 and field5 = 'active')"
	bin := CompileSQL(sql)

	row := make(map[string]interface{})

	RunVM(row, bin)
}

///////////////////////////////////////////////////////////////////Test Only//////////////////////////////////////////////////////////////////////////

type ExecuteActions interface {
	ExecuteJoin(tree *sqlparserproject.CommandTree)
}
type CustomAction struct {
	ExecuteActions
}

var _hAction ExecuteActions

func SetActionHandler(hAction ExecuteActions) {
	_hAction = hAction
}

type Executable struct {
	Program []uint32
	Data    []string
}

type Instruction struct {
	Instruction string
	Reference   map[string]*interface{}
}

type IntermediateLanguageAST struct {
	CommandName     string
	CommandType     string
	InstructionList []Instruction
	Param1          string
	Param2          string
	Children        []IntermediateLanguageAST
	ExecuteLater    []IntermediateLanguageAST
}

const (
	MOV   uint16 = 0x0001
	MOV_A        = 0x000A
	MOV_B        = 0x000B
	PUSH         = 0x0011
	POP          = 0x0012
	CMP          = 0x0013
	JE           = 0x0014
	JMP          = 0x0015
	JG           = 0x0016
)

func RunVM(row map[string]interface{}, bin Executable) {
	for _, line := range bin.Program {

		opcode := line >> 16
		arg := line & 0xFFFF

		fmt.Println(opcode == POP)
		fmt.Println(arg == 0x000010)

	}

}
func CompileSQL(query string) Executable {
	var bin Executable
	var il IntermediateLanguageAST
	var dwordList []string

	ast := sqlparserproject.ExecuteParsingProcess(query)

	ReadThroughASTtoIL(ast, &il, &dwordList)
	ReadThroughILtoBIN(il, &bin)

	mocProgram := []uint32{
		0x00010042,
		0x00120010,
		0x00030000,
	}

	bin.Program = mocProgram

	return bin

}

func ReadThroughASTtoIL(tree sqlparserproject.CommandTree, il *IntermediateLanguageAST, dwordList *[]string) {
	//need to identify if we have select in the beginning or we already went through it
	var laterProcess []sqlparserproject.CommandTree
	for _, leaf := range tree.CommandParts {
		switch strings.ToLower(leaf.TypeToken) {
		case "fields_select":
			laterProcess = append(laterProcess, leaf)
			break
		case "tables_from":
		case "where_fields":
			ReadThroughASTtoIL(leaf, il, dwordList)
		case "tables_from_command":
			//
			var lineInst Instruction
			lineInst.Instruction = "iterate"
			ref := make(map[string]interface{})

			word := leaf.ClauseName
			*dwordList = append(*dwordList, word)
			ref["table"] = len(*dwordList) - 1

			//lineInst.Reference =

		case "field_select_to_show":

		case "join":
			_hAction.ExecuteJoin(&tree)
		default:
			break
		}

	}
	if len(laterProcess) > 0 {

	}

}

func ReadThroughILtoBIN(il IntermediateLanguageAST, bin *Executable) {

}
