package dream_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestCompiler_IndexedStrings(t *testing.T) {
	checkStringOwnership(t, "indexed_string_copy.dr", 4, []string{
		"text=dream_string_copy((values[(index++)]));",
		"nested=dream_string_copy((values[0]));",
		"snapshot=dream_string_copy((values[0]));",
		"absent=dream_string_copy((nullable[0]));",
		"dr_release(nested);", "dr_release(text);",
	}, "literal\nliteral\nliteral\n1\nliteral\ndynamic value\ndynamic value\ndynamic value\n1\ndynamic value\ndynamic value\ndynamic value\ndynamic value\n")
}

func TestCompiler_LiteralStrings(t *testing.T) {
	checkStringOwnership(t, "literal_string_copy.dr", 8, []string{
		`text=dream_string_copy("literal");`,
		`empty=dream_string_copy("");`,
		`escaped=dream_string_copy("quote:\"ok\"");`,
		`staticText=dream_string_copy("static");`,
		`instanceText=dream_string_copy("instance");`,
		`repeated=dream_string_copy("loop");`,
		`globalText=dream_string_copy("global");`,
		`managed=(dream_concat("dynamic","value"));`,
		"dr_release(text);", "dr_release(empty);", "dr_release(escaped);",
		"dr_release(managed);", "dr_release(staticText);", "dr_release(instanceText);",
		"dr_release(repeated);",
	}, "literal\nempty\nquote: \"ok\"\nliteral\ndynamic value\nstatic\ninstance\nloop\nloop\nglobal\n")
}

func TestCompiler_IdentifierStrings(t *testing.T) {
	checkStringOwnership(t, "identifier_string_copy.dr", 12, []string{
		"first=dream_string_copy(borrowed);",
		"nested=dream_string_copy(first);",
		"chained=dream_string_copy(nested);",
		"staticText=dream_string_copy(staticInput);",
		"instanceText=dream_string_copy(instanceInput);",
		"snapshot=dream_string_copy(backing);",
		"absent=dream_string_copy(nullable);",
		"globalSnapshot=dream_string_copy(globalBacking);",
		"repeated=dream_string_copy(globalSnapshot);",
		`backing=(dream_concat("owned","value"));`,
		`globalBacking=(dream_concat("dynamic","value"));`,
		"dr_release(first);", "dr_release(nested);", "dr_release(chained);",
		"dr_release(staticText);", "dr_release(instanceText);",
		"dr_release(snapshot);", "dr_release(backing);", "dr_release(repeated);",
		"dr_release(nullable);", "dr_release(absent);",
	},
		"literal\nliteral\nliteral\nliteral\nliteral\ndynamic value\ndynamic value\ndynamic value\ndynamic value\ndynamic value\nstatic\ninstance\nowned value\nowned value\ndynamic value\ndynamic value\nnull\ndynamic value\ndynamic value\n")
}

func TestCompiler_MemberStrings(t *testing.T) {
	checkStringOwnership(t, "member_string_copy.dr", 16, []string{
		"thisCopy=dream_string_copy(((structBase*)this)->value);",
		"nested=dream_string_copy(((structBase*)this)->value);",
		"staticCopy=dream_string_copy(Base_shared);",
		"baseCopy=dream_string_copy(((structBase*)this)->value);",
		"fieldCopy=dream_string_copy(((structBase*)literalOwner)->value);",
		"dynamicCopy=dream_string_copy(((structBase*)managedOwner)->value);",
		"absent=dream_string_copy(((structBase*)nullOwner)->value);",
		"temporary=dream_string_copy(((structFresh*)({structFresh*tmp=dr_alloc(sizeof(structFresh));Fresh_init(tmp);tmp;}))->value);",
		"globalCopy=dream_string_copy(((structBase*)globalOwner)->value);",
		"repeated=dream_string_copy(Base_shared);",
		`backing=(dream_concat("managed","value"));`,
		`globalBacking=(dream_concat("static","value"));`,
		"dr_release(thisCopy);", "dr_release(nested);", "dr_release(staticCopy);",
		"dr_release(baseCopy);", "dr_release(fieldCopy);", "dr_release(literalOwner);",
		"dr_release(dynamicCopy);", "dr_release(managedOwner);", "dr_release(backing);",
		"dr_release(absent);", "dr_release(nullOwner);", "dr_release(temporary);",
		"dr_release(repeated);",
	}, "literal\nliteral\nliteral\nliteral\nliteral\nliteral\nliteral\nliteral\nmanaged value\nmanaged value\nmanaged value\nmanaged value\nmanaged value\nmanaged value\nmanaged value\nmanaged value\nmanaged value\nnull\ncreated\ntemporary\nstatic value\nstatic value\nstatic value\nglobal\nglobal\nglobal\nchanged\n")
}

func TestCompiler_ForStrings(t *testing.T) {
	checkStringOwnership(t, "for_string_copy.dr", 9, []string{
		`zero=dream_string_copy("zero");`,
		`repeated=dream_string_copy(source);`,
		`indexed=dream_string_copy((values[(index++)]));`,
		`member=dream_string_copy(HeaderSource_text);`,
		`managed=(dream_concat("owned","value"));`,
		`absent=dream_string_copy((values[1]));`,
		`stopped=dream_string_copy("break");`,
		`continued=dream_string_copy("continue");`,
		`repeated=dream_string_copy("reused");`,
		`top=dream_string_copy("top");`,
		"}dr_release(zero);}", "}dr_release(repeated);}",
		"}dr_release(indexed);}", "}dr_release(member);}",
		"}dr_release(managed);}", "}dr_release(absent);}",
		"}dr_release(stopped);}", "}dr_release(continued);}",
		"}dr_release(top);}",
	},
		"source value\nsource value\nsource value\nsource value\n1\nfield\nowned value\nnull\nbreak\ncontinue\nsource value\nreused\ntop\n")
}

func TestCompiler_CallStrings(t *testing.T) {
	// P0022 additionally releases globalBacking's old allocation on replacement.
	checkStringOwnership(t, "call_string_copy.dr", 15, []string{
		`literalText=dream_string_copy(@entry@literal());`,
		`emptyText=dream_string_copy(@entry@empty());`,
		`alias=dream_string_copy(@entry@borrow(backing));`,
		`nested=dream_string_copy(@entry@borrow(alias));`,
		`freshText=dream_string_copy(@entry@fresh());`,
		`localText=dream_string_copy(@entry@fromLocal());`,
		`nullText=dream_string_copy(@entry@borrow(absent));`,
		`staticText=dream_string_copy(Reader_getStatic());`,
		`instanceText=dream_string_copy(Reader_getInstance(((structReader*)reader)));`,
		`baseText=dream_string_copy(Base_get(((structBase*)this)));`,
		`zero=dream_string_copy(@entry@literal());`,
		`header=dream_string_copy(@entry@borrow(backing));`,
		`repeated=dream_string_copy(@entry@borrow("tick"));`,
		`globalText=dream_string_copy(@entry@once());`,
		`globalSnapshot=dream_string_copy(@entry@borrow(globalBacking));`,
		`__dream_string_assign(&globalBacking,"changed");`,
		`dr_release(literalText);`, `dr_release(emptyText);`, `dr_release(alias);`,
		`dr_release(nested);`, `dr_release(freshText);`, `dr_release(localText);`,
		`dr_release(nullText);`, `dr_release(staticText);`, `dr_release(instanceText);`,
		`dr_release(reader);`, `dr_release(baseText);`, `dr_release(repeated);`,
		`}dr_release(zero);}`, `}dr_release(header);}`,
	},
		"literal\nempty\nbacking value\nbacking value\nbacking value\nfresh value\nlocal value\nnull\nstatic\ninstance\nbase\ntick\ntick\nbacking value\nbacking value\nonce\nbacking value\nbacking value\nglobal\n")
}

func TestCompiler_AssignedStrings(t *testing.T) {
	checkStringOwnership(t, "assigned_string_copy.dr", 39, []string{
		`char*copy=dream_string_copy(text);dr_release(*slot);*slot=copy;returncopy;`,
		`replaced=dream_string_copy("old");`,
		`__dream_string_assign(&replaced,"literal");`,
		`__dream_string_assign(&text,backing);`,
		`__dream_string_assign(&text,text);`,
		`__dream_string_assign(&text,@entry@borrow(text));`,
		`__dream_string_assign(&text,source);`,
		`__dream_string_assign(&text,(values[(index++)]));`,
		`__dream_string_assign(&text,absent);`,
		`__dream_string_assign(&text,((void*)0));`,
		`__dream_string_assign(&text,"");`,
		`__dream_string_assign(&text,@entry@once(backing));`,
		`__dream_string_assign(&text,(dream_concat(text,"appended")));`,
		`__dream_string_assign(&text,@entry@fresh());`,
		`@entry@borrow(__dream_string_assign(&text,"expression"))`,
		`__dream_string_assign(&text,__dream_string_assign(&other,"chain"));`,
		`__dream_string_assign(&text,__dream_string_assign(&text,"nestedassignment"));`,
		`pending=NULL;`, `untouched=NULL;`,
		`__dream_string_assign(&pending,"pending");`,
		`managed=(dream_concat("managed","old"));`,
		`__dream_string_assign(&managed,backing);`,
		`__dream_string_assign(&nullStart,backing);`,
		`__dream_string_assign(&nullStart,((void*)0));`,
		`__dream_string_assign(&header,@entry@borrow(header)))`,
		`}dr_release(header);}`, `__dream_string_assign(&repeated,backing);`,
		`__dream_string_assign(&staticText,"static");`,
		`__dream_string_assign(&instanceText,"instance");`,
		`__dream_string_assign(&baseText,((structBase*)this)->field);`,
		`(input="parameter");`, `(((structBase*)this)->field="base");`,
		`((nullable[0])=globalBacking);`,
		`__dream_string_assign(&globalText,"topliteral");`,
		`__dream_string_assign(&globalText,globalBacking);`,
		`dr_release(text);`, `dr_release(other);`, `dr_release(pending);`,
		`dr_release(untouched);`, `dr_release(managed);`, `dr_release(nullStart);`,
	}, "literal\nbacking value\nbacking value\nbacking value\nnested value\nbacking value\n1\nnull\nstill null\nempty\nonce\nbacking value\nbacking value appended\nfresh value\nexpression\nchain\nchain\nnested assignment\npending\nbacking value\ncleared\nheader\nheader\nbacking value\nbacking value\nstatic\ninstance\nbase\nparameter\nbacking value\ntop literal\nbacking value\nbacking value\n")
}

func TestCompiler_StringContainers(t *testing.T) {
	t.Run("array", func(t *testing.T) {
		checkStringOwnership(t, "array_string_storage.dr", 8, []string{
			`char*localValues[4];`, `char*nestedValues[1];`,
			`nestedCopy=dream_string_copy((nestedValues[0]));`,
			`__dream_string_assign(&owner,"changed");`,
			`dr_release(nestedCopy);`, `dr_release(repeatedCopy);`,
			`dr_release(staticCopy);`, `dr_release(instanceCopy);`,
			`dr_release(owner);`, `dr_release(reader);`,
		}, "owned array\nliteral\nbacking value\nowned array\nnull element\nbacking value\nowned array\nchanged\nchanged\nchanged\nstatic\ninstance\nbacking value\n",
			`dr_release(localValues);`, `dr_release(nestedValues);`,
			`dr_release(repeatedValues);`, `dr_release(unusedValues);`,
			`dr_release(staticValues);`, `dr_release(instanceValues);`)
	})
	t.Run("pointer", func(t *testing.T) {
		checkStringOwnership(t, "pointer_string_storage.dr", 7, []string{
			`char**alias=input;`, `char**nestedAlias=alias;`,
			`(nestedAlias=other);`, `(nullAlias=((void*)0));`,
			`nestedCopy=dream_string_copy((nestedAlias[0]));`,
			`reboundCopy=dream_string_copy((nestedAlias[0]));`,
			`dr_release(nestedCopy);`, `dr_release(reboundCopy);`,
			`dr_release(absentCopy);`, `dr_release(repeatedCopy);`,
			`dr_release(staticCopy);`, `dr_release(instanceCopy);`,
			`dr_release(reader);`,
		}, "backing value\nalternate\nnull element\nbacking value\nbacking value\nnull pointer\nbacking value\nbacking value\nbacking value\nbacking value\nbacking value\n",
			`dr_release(alias);`, `dr_release(nestedAlias);`,
			`dr_release(nullAlias);`, `dr_release(repeatedAlias);`,
			`dr_release(unusedAlias);`, `dr_release(staticAlias);`,
			`dr_release(instanceAlias);`, `dr_release(input);`, `dr_release(other);`)
	})
}

func TestCompiler_LoopExitStrings(t *testing.T) {
	checkStringOwnership(t, "loop_exit_strings.dr", 37, []string{
		// The exact sequences end at the jump: later declarations, surviving
		// outer bindings and for headers must not be included in cleanup.
		`dr_release(deep);dr_release(absent);dr_release(empty);dr_release(whileBody);continue;}`,
		`dr_release(deep);dr_release(absent);dr_release(empty);dr_release(whileBody);break;}`,
		`dr_release(doBody);continue;}`, `dr_release(doBody);break;}`,
		`dr_release(switchContinue);dr_release(forBody);continue;}`,
		`dr_release(switchBreak);break;}`, `{dr_release(forBody);break;}`,
		`{dr_release(innerBody);continue;}`, `{dr_release(innerBody);break;}`,
		`}dr_release(innerHeader);}`, `{dr_release(outerBody);break;}`,
		`{dr_release(loopInSwitch);break;}`, `{dr_release(caseOwner);break;}`,
		`{dr_release(staticText);continue;}`, `{dr_release(instanceText);break;}`,
		`{dr_release(topBody);continue;}`, `{dr_release(topBody);break;}`,
		`}dr_release(header);}`, `}dr_release(topHeader);}`,
	},
		"backing value\nnormal\ndo value\nbacking value\nbacking value\ndefault\nbacking value\nbacking value\nouter loop\ncase\nouter\nbacking value\nstatic\ninstance\ntop\nbacking value\n",
		`dr_release(localValues);`, `dr_release(alias);`, `dr_release(source);`,
		`dr_release(input);`)
}

func TestCompiler_ConditionalStrings(t *testing.T) {
	checkStringOwnership(t, "conditional_string_copy.dr", 22, []string{
		// 19 exercise releases + two method locals + replaced top-level backing.
		// Wrapping the complete conditional preserves C's selected-branch evaluation.
		`literal=dream_string_copy((1?"literal":@entry@forbidden()));`,
		`empty=dream_string_copy((0?@entry@forbidden():""));`,
		`borrowed=dream_string_copy((0?@entry@forbidden():backing));`,
		`reverse=dream_string_copy((1?backing:@entry@forbidden()));`,
		`nullThen=dream_string_copy((1?absent:@entry@forbidden()));`,
		`nullElse=dream_string_copy((0?@entry@forbidden():absent));`,
		`nested=dream_string_copy((1?(0?@entry@forbidden():backing):@entry@forbidden()));`,
		`effects=dream_string_copy((@entry@condition()?@entry@selected():@entry@forbidden()));`,
		`indexed=dream_string_copy((1?(values[(index++)]):(values[(index++)])));`,
		`selectedCopy=dream_string_copy((1?source:absent));`,
		`managedThen=dream_string_copy((1?(dream_concat("owned","then")):@entry@forbidden()));`,
		`managedElse=dream_string_copy((0?@entry@forbidden():(dream_concat("owned","else"))));`,
		`replaced=dream_string_copy((1?backing:absent));`,
		`__dream_string_assign(&replaced,"changed");`,
		`header=dream_string_copy((1?backing:absent));`,
		`repeated=dream_string_copy(((i==0)?backing:header));`,
		`stopped=dream_string_copy((0?absent:backing));`,
		`dr_release(repeated);continue;`, `dr_release(stopped);break;`,
		`}dr_release(header);}`, `dr_release(selectedCopy);`,
		`staticText=dream_string_copy((0?@entry@forbidden():"static"));`,
		`instanceText=dream_string_copy((1?"instance":@entry@forbidden()));`,
		`globalSnapshot=dream_string_copy((0?@entry@forbidden():globalBacking));`,
		`dr_release(literal);`, `dr_release(borrowed);`, `dr_release(reverse);`,
		`dr_release(nullThen);`, `dr_release(nullElse);`, `dr_release(nested);`,
		`dr_release(effects);`, `dr_release(indexed);`, `dr_release(snapshot);`,
	}, "literal\nempty\nbacking value\nbacking value\nnull then\nnull else\nbacking value\ncondition\nselected\ncall\nbacking value\n1\ninner value\ninner value\nowned then\nowned else\nchanged\nbacking value\nbacking value\nbacking value\nbacking value\nstatic\ninstance\nbacking value\n")
}

func TestCompiler_AssignmentInitializers(t *testing.T) {
	// 26 exercise releases, two method copies and two top-level replacements.
	checkStringOwnership(t, "assignment_initializer_copy.dr", 30, []string{
		`copy=dream_string_copy(__dream_string_assign(&source,"next"));`,
		`__dream_string_assign(&copy,"copychanged");`,
		`self=dream_string_copy(__dream_string_assign(&source,source));`,
		`chain=dream_string_copy(__dream_string_assign(&source,__dream_string_assign(&source,"chain")));`,
		`indexed=dream_string_copy(((values[(index++)])=@entry@once(backing)));`,
		`parameter=dream_string_copy((backing="parameter"));`,
		`field=dream_string_copy((Reader_shared=absent));`,
		`empty=dream_string_copy(((values[1])=""));`,
		`nullCopy=dream_string_copy(__dream_string_assign(&source,absent));`,
		`pending=dream_string_copy(((values[0])=backing));`,
		`__dream_string_assign(&pending,"replaced");`,
		`header=dream_string_copy(__dream_string_assign(&source,"header"));`,
		`repeated=dream_string_copy(__dream_string_assign(&source,header));`,
		`dr_release(repeated);continue;`, `}dr_release(header);}`,
		`zero=dream_string_copy(__dream_string_assign(&source,"zero"));`,
		`}dr_release(zero);}`,
		`stopped=dream_string_copy(__dream_string_assign(&source,"break"));`,
		`dr_release(stopped);break;`,
		`freshCopy=dream_string_copy(__dream_string_assign(&source,(dream_concat("fresh","value"))));`,
		`staticText=dream_string_copy((input="static"));`,
		`instanceText=dream_string_copy((((structReader*)this)->field="instance"));`,
		`globalCopy=dream_string_copy(__dream_string_assign(&globalSource,"top"));`,
		`__dream_string_assign(&globalSource,"changed");`,
		`dr_release(copy);`, `dr_release(source);`, `dr_release(self);`,
		`dr_release(chain);`, `dr_release(indexed);`, `dr_release(parameter);`,
		`dr_release(field);`, `dr_release(empty);`, `dr_release(nullCopy);`,
		`dr_release(pending);`, `dr_release(freshCopy);`,
		`dr_release(staticText);`, `dr_release(instanceText);`,
	},
		"next\nnext\ncopy changed\nnext\nchain\nonce\n1\nbacking value\nbacking value\nparameter\nparameter\nnull field\nempty\nnull copy\nnext\nreplaced\nheader\nheader\nbreak\nfresh value\nstatic\ninstance\ntop\n")
}

func TestCompiler_AppendedStrings(t *testing.T) {
	importBorrowedCallees := func(program string) (string, string) {
		functions, rest, _ := strings.Cut(program, "func string combine(")
		rest = strings.NewReplacer("borrowed(", "labels.borrowed(",
			"observed(", "labels.observed(").Replace(rest)
		exports := strings.ReplaceAll(functions, "\nfunc string ", "\nexport func string ")
		return "import labels;\nfunc string combine(" + rest, "module labels;\n" + exports
	}
	withFourthJoinImports := func(program string) (string, string) {
		factories, exercise, _ := strings.Cut(program, "func void exercise()")
		exercise = strings.NewReplacer("fourth(", "labels.fourth(", "fifth(", "labels.fifth(",
			"borrowed(", "labels.borrowed(", "showText(", "labels.showText(",
			"view(", "labels.view(", "viewExtra(", "labels.viewExtra(").Replace(exercise)
		exports := strings.NewReplacer("\nfunc string ", "\nexport func string ",
			"\nfunc void ", "\nexport func void ").Replace(factories)
		return "import labels;\nfunc void exercise()" + exercise,
			"module labels;\n" + exports
	}

	// 43 exercise releases, four method releases, two top-level replacements.
	checkStringOwnership(t, "appended_string_copy.dr", 49, []string{
		`staticchar*__dream_string_append(constchar**slot,constchar*text)`,
		`char*joined=dream_concat(*slot?*slot:"",text?text:"");dr_release(*slot);*slot=joined;returnjoined;`,
		`__dream_string_append(&text,"literal");`,
		`snapshot=dream_string_copy(__dream_string_append(&text,text));`,
		`dr_console_writeln(__dream_string_append(&selected,@entry@once((values[(index++)]))));`,
		`__dream_string_append(&selected,Reader_shared);`,
		`__dream_string_append(&survivor,source);`,
		`__dream_string_append(&empty,absent);`,
		`__dream_string_append(&nullable,((void*)0));`,
		`__dream_string_append(&nullable,(values[1]));`,
		`nestedCopy=dream_string_copy(__dream_string_append(&nested,__dream_string_append(&nested,"B")));`,
		`__dream_string_append(&text,__dream_string_assign(&text,"plainexpression"))`,
		`__dream_string_append(&fresh,(dream_concat("fresh","value")));`,
		`body=dream_string_copy(__dream_string_append(&header,""));`,
		`__dream_string_append(&header,"x"))`, `}dr_release(header);}`,
		`dr_release(body);continue;`, `dr_release(body);dr_release(stopped);break;`,
		`zero=dream_string_copy(__dream_string_append(&text,""));`, `}dr_release(zero);}`,
		`topCopy=dream_string_copy(__dream_string_append(&top,"value"));`,
		`__dream_string_append(&top,"changed");`,
		`(number+=2);`, `(real+=2.0);`,
	}, "start literal\nstart literalstart literal\nstart literalstart literal\nchanged\nonce\nleft borrowed\n1\nleft borrowed field\nborrowed\nalive source\nempty\nnull left\nnull left\nABAB\nABAB\nplain expressionplain expression\nfresh value\nloopx\nloopxx\nstopx\n7\n3.500000\nstatic value\ninstance value\ntop value\nborrowed\n")

	t.Run("owned_factory_console", func(t *testing.T) {
		checkStorageOwnership(t, "owned_call_append_console.dr", 20008, []string{
			`dr_console_write(__dream_string_append_owned(&text,@entry@empty()));`,
			`dr_console_writeln(__dream_string_append_owned(&changed,@entry@clone(__dream_string_assign(&changed,"new"),(count++))));`,
			`dr_console_write(__dream_string_append_owned(&nullable,@entry@absent()));`,
			`dr_console_write(__dream_string_append(&alias,@entry@borrowed(alias)));`,
		}, "newnew\nnewnew!\n1\n[]\nsamesame\n", true)
	})

	t.Run("returned_join_console", func(t *testing.T) {
		// Four releases per iteration, plus seven for the replaced destination
		// and two for the borrowed self-append and its cleanup.
		checkStorageOwnership(t, "owned_returned_join_append_console.dr", 40009, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`return__dream_string_append_owned(&result,@entry@empty());`,
			`dr_console_write(__dream_string_append_owned(&text,@entry@joined("",0)));`,
			`dr_console_writeln(__dream_string_append_owned(&changed,@entry@joined(__dream_string_assign(&changed,"new"),(count++))));`,
			`__dream_string_append(&changed,"!");`, `dr_console_writeln(changed);`,
			`dr_console_writeln(__dream_string_append(&alias,@entry@borrowed(alias)));`, `dr_console_writeln(alias);`,
		}, "newnew\nnewnew!\n1\nsamesame\nsamesame\n", true)
	})

	t.Run("owned_factory_wrapper", func(t *testing.T) {
		checkStorageOwnership(t, "owned_call_append_wrapper.dr", 20008, []string{
			`@entry@showText(__dream_string_append_owned(&text,@entry@empty()));`,
			`@entry@view(__dream_string_append_owned(&changed,@entry@clone(__dream_string_assign(&changed,"new"),(count++))));`,
			`@entry@showText(__dream_string_append_owned(&nullable,@entry@absent()));`,
			`@entry@view(__dream_string_append(&alias,@entry@borrowed(alias)));`,
		}, "newnew\nnewnew!\n1\n[]\nsamesame\n", true)
	})

	t.Run("returned_join_wrapper", func(t *testing.T) {
		// Four releases per iteration, plus seven for the replaced destination
		// and two for the borrowed self-append and its cleanup.
		checkStorageOwnership(t, "owned_returned_join_append_wrapper.dr", 40009, []string{
			`return__dream_string_append_owned(&result,@entry@empty());`,
			`@entry@showText(__dream_string_append_owned(&text,@entry@joined("",0)));`,
			`@entry@view(__dream_string_append_owned(&changed,@entry@joined(__dream_string_assign(&changed,"new"),(count++))));`,
			`__dream_string_append(&changed,"!");`, `dr_console_writeln(changed);`,
			`@entry@view(__dream_string_append(&alias,@entry@borrowed(alias)));`, `dr_console_writeln(alias);`,
		}, "newnew\nnewnew!\n1\nsamesame\nsamesame\n", true)
	})

	t.Run("returned_join_return", func(t *testing.T) {
		// Each nested call releases two initial strings, two append operands,
		// and the adopted outer join. The original updated result stays registered.
		checkStorageOwnershipWithLiveCount(t, "owned_returned_join_append_return.dr", 50, []string{
			`return__dream_string_append_owned(&result,@entry@owned());`,
			`return__dream_string_append_owned(&text,@entry@joined("inner-",0));`,
			`return__dream_string_append_owned(&text,@entry@joined(__dream_string_assign(&text,"new"),@entry@announce()));`,
			`snapshot=@entry@nested();`,
			`changed=dream_string_copy(@entry@updated(1));`,
			`return__dream_string_append(&text,@entry@borrowed(source));`,
			ownedArgumentBlock("@entry@borrowedJoin(backing)", "dr_console_writeln", "dreamOwnedArgument0"),
		}, strings.Repeat("outer-inner-value\n", 8)+"once\nnewnewvalue!\nleftright\nright\n", 1)
	})

	t.Run("nested_join_return", func(t *testing.T) {
		// Scope cleanup releases extended's adopted join. Console releases
		// beyond's fourth join and borrowedJoin's join. The original updated
		// result remains live before shutdown.
		checkStorageOwnershipWithLiveCount(t, "owned_nested_join_append_return.dr", 28, []string{
			`return__dream_string_append_owned(&inner,@entry@owned());`,
			`return__dream_string_append_owned(&outer,@entry@joined());`,
			`return__dream_string_append_owned(&text,@entry@nested("outer-",0));`,
			`return__dream_string_append_owned(&text,@entry@nested(__dream_string_assign(&text,"new"),@entry@announce()));`,
			`snapshot=@entry@extended();`,
			`changed=dream_string_copy(@entry@updated(1));`,
			`return__dream_string_append(&text,@entry@borrowed(source));`,
			`return__dream_string_append_owned(&text,@entry@extended());`,
			ownedArgumentBlock("@entry@borrowedJoin(backing)", "dr_console_writeln", "dreamOwnedArgument0"),
			ownedArgumentBlock("@entry@beyond()", "dr_console_writeln", "dreamOwnedArgument0"),
		}, "start-outer-inner-B\nonce\nnewnewinner-B!\nleftright\nright\nlimit-start-outer-inner-B\n", 1)
	})

	t.Run("triple_join_return", func(t *testing.T) {
		// Both updated results and beyond's fifth join remain live. The append
		// in beyond consumes the fourth join, and Console releases borrowedJoin.
		checkStorageOwnershipWithLiveCount(t, "owned_triple_join_append_return.dr", 34, []string{
			`return__dream_string_append_owned(&third,@entry@nested());`,
			`return__dream_string_append_owned(&text,@entry@extended("third-",0));`,
			`return__dream_string_append_owned(&text,@entry@extended(__dream_string_assign(&text,"new"),@entry@announce((count++))));`,
			`snapshot=@entry@fourth();`,
			`return__dream_string_append(&text,@entry@borrowed(source));`,
			ownedArgumentBlock("@entry@borrowedJoin(backing)", "dr_console_writeln", "dreamOwnedArgument0"),
			`return__dream_string_append_owned(&text,@entry@fourth());`,
		}, "start-third-outer-inner-B!\n7\nnewnewouter-inner-B\nold\nleftright\nright\nlimit-start-third-outer-inner-B\n", 3)
	})

	withFourthReturnImports := func(program string) (string, string) {
		factories, rest, _ := strings.Cut(program, "func int announce(")
		rest = strings.NewReplacer("fourth(", "labels.fourth(",
			"borrowed(", "labels.borrowed(").Replace(rest)
		exports := strings.ReplaceAll(factories, "\nfunc string ", "\nexport func string ")
		return "import labels;\nfunc int announce(" + rest, "module labels;\n" + exports
	}
	t.Run("fourth_join_return", func(t *testing.T) {
		// Each updated call leaves a result live. The unsupported operand in
		// beyond leaves both the fifth and sixth joins live.
		checkStorageOwnershipWithModule(t, "owned_fourth_join_append_return.dr", 27, []string{
			`return__dream_string_append_owned(&last,@module@extended());`,
			`return__dream_string_append_owned(&text,@module@fourth(__dream_string_assign(&text,"new"),@entry@announce((count++))));`,
			`result=dream_string_copy(@entry@updated(1));`,
			`return__dream_string_append(&text,@module@borrowed(source));`,
			ownedArgumentBlock("@entry@borrowedJoin(backing)", "dr_console_writeln", "dreamOwnedArgument0"),
			`return__dream_string_append_owned(&text,@module@fourth("fourth-",0));`,
			`return__dream_string_append(&text,@entry@fifth());`,
		}, "7\nnewnewthird-outer-inner-B!\nold\nleftright\nright\nlimit-fifth-fourth-third-outer-inner-B\n", 4, withFourthReturnImports)
	})

	t.Run("append_return_local_cleanup", func(t *testing.T) {
		// The append path releases ten inputs and prefix. The other path releases
		// prefix, and the caller releases its copy and the result of appending "!".
		// The two original return values stay live for the caller.
		checkStorageOwnershipWithModule(t, "owned_append_return_cleanup.dr", 14, []string{
			`return__dream_string_append_owned(&last,@module@extended());`,
			`__dream_return_0=__dream_string_append_owned(&text,@module@fourth(prefix,@entry@announce((count++))));dr_release(prefix);return__dream_return_0;}`,
			`__dream_return_0=text;dr_release(prefix);return__dream_return_0;}`,
			`result=dream_string_copy(@entry@combine(1));`,
			`dr_console_writeln(@entry@combine(0));`,
		}, "7\nleft-seed-third-outer-inner-B!\nleft-\n", 2, withFourthReturnImports)
	})

	t.Run("borrowed_append_return_cleanup", func(t *testing.T) {
		// The four returned joins or locals stay live. The unproven call
		// in conservative also leaves its backing allocation live.
		checkStorageOwnershipWithModule(t, "borrowed_append_return_cleanup.dr", 8, []string{
			`__dream_return_0=__dream_string_append(&text,@module@borrowed(prefix));dr_release(prefix);return__dream_return_0;}`,
			`__dream_return_0=text;dr_release(prefix);return__dream_return_0;}`,
			`__dream_return_0=__dream_string_append(&text,@module@borrowed(text));dr_release(spare);return__dream_return_0;}`,
			`return__dream_string_append(&text,@module@observed(prefix));`,
			`result=dream_string_copy(@entry@combine(1));`,
		}, "left-seed!\nleft-\nechoecho\nspare\nleft-spare\n", 5, importBorrowedCallees,
			`__dream_string_append_owned(&text,@module@borrowed(`)
	})

	t.Run("named_local_append_return_cleanup", func(t *testing.T) {
		// Releases the old destinations, each branch's prefix, the self-append's
		// spare, and the caller's replaced copy and two locals. Four returns survive.
		checkStorageOwnershipWithLiveCount(t, "named_local_append_return_cleanup.dr", 9, []string{
			`{constchar*__dream_return_0=__dream_string_append(&text,prefix);dr_release(prefix);return__dream_return_0;}`,
			`__dream_return_0=text;dr_release(prefix);return__dream_return_0;}`,
			`__dream_return_0=__dream_string_append(&text,text);dr_release(spare);return__dream_return_0;}`,
			`return__dream_string_append(&text,source);`,
			`result=dream_string_copy(@entry@combine(1));`,
		}, "left-seed!\nleft-\nechoecho\nleft-borrowed\nborrowed\n", 4,
			`__dream_string_append_owned(&text,prefix)`, `__dream_string_append_owned(&text,text)`)
	})

	t.Run("borrowed_parameter_append_return_cleanup", func(t *testing.T) {
		// Three appends release their old destination. The qualified function
		// releases spare on all three calls, and the caller releases input.
		// The four return values and the rebound case's retained local survive.
		checkStorageOwnershipWithLiveCount(t, "borrowed_parameter_append_return_cleanup.dr", 7, []string{
			`{constchar*__dream_return_0=__dream_string_append(&text,source);dr_release(spare);return__dream_return_0;}`,
			`__dream_return_0=text;dr_release(spare);return__dream_return_0;}`,
			`(source=retained);`,
			`return__dream_string_append(&text,source);dr_release(retained);`,
		}, "left-borrowed\nborrowed\nleft-\nleft-\nleft-rebound\nborrowed\n", 5,
			`dr_release(source);`, `__dream_string_append_owned(&text,source)`)
	})

	t.Run("literal_append_return_cleanup", func(t *testing.T) {
		// Releases the old destination, the two locals on each branch,
		// blankSpare, and the caller's initial copy and appended value.
		// The three values returned to the caller stay live.
		checkStorageOwnershipWithLiveCount(t, "literal_append_return_cleanup.dr", 8, []string{
			`{constchar*__dream_return_0=__dream_string_append(&text,"suffix");dr_release(inner);dr_release(spare);return__dream_return_0;}`,
			`__dream_return_0=text;dr_release(spare);return__dream_return_0;}`,
			`__dream_return_0=__dream_string_append(&text,"");dr_release(blankSpare);return__dream_return_0;}`,
			`result=dream_string_copy(@entry@combine(1));`,
		}, "left-suffix!\nleft-\n[]\n", 3,
			`dr_release("suffix");`, `__dream_string_append_owned(&text,"suffix")`, `__dream_string_append_owned(&text,"")`)
	})

	t.Run("conditional_literal_append_return_cleanup", func(t *testing.T) {
		// Each call releases the old destination and both locals. The caller
		// releases its initial copy and appended value. All three joins survive.
		checkStorageOwnershipWithLiveCount(t, "conditional_literal_append_return_cleanup.dr", 11, []string{
			`{constchar*__dream_return_0=__dream_string_append(&text,(@entry@choose(first,spare)?"one":(@entry@choose(second,inner)?"two":"three")));dr_release(inner);dr_release(spare);return__dream_return_0;}`,
			`result=dream_string_copy(@entry@combine(1,1));`,
			`__dream_string_append(&result,(1?"!":"?"));`,
		}, "outer:left-one!\nouter:inner:left-two\nouter:inner:left-three\n", 3,
			`__dream_string_append_owned(&text,`)
	})

	t.Run("conditional_local_append_return_cleanup", func(t *testing.T) {
		// Each call releases the old destination and both other locals,
		// even when the destination is also the selected operand. The
		// caller releases its old and new copies plus ending. Three joins survive.
		checkStorageOwnershipWithLiveCount(t, "conditional_local_append_return_cleanup.dr", 12, []string{
			`{constchar*__dream_return_0=__dream_string_append(&text,(@entry@choose(first,"outer:")?suffix:(@entry@choose(second,spare)?text:"!")));dr_release(spare);dr_release(suffix);return__dream_return_0;}`,
			`result=dream_string_copy(@entry@combine(1,1));`,
			`__dream_string_append(&result,(@entry@choose(1,"edit:")?ending:result));`,
		}, "outer:edit:left-seed!\nouter:inner:left-left-\nouter:inner:left-!\n", 3,
			`__dream_string_append_owned(&text,`, `__dream_string_append_owned(&result,`)
	})

	t.Run("conditional_parameter_append_return_cleanup", func(t *testing.T) {
		// Four qualified returns each release the old destination and both other
		// locals. The controls release only their old destinations. The caller and
		// statement release three more, leaving six joins and two rebound locals.
		checkStorageOwnershipWithLiveCount(t, "conditional_parameter_append_return_cleanup.dr", 17, []string{
			`{constchar*__dream_return_0=__dream_string_append(&text,(@entry@choose(first,"outer:")?source:(@entry@choose(second,spare)?fallback:(third?suffix:"!"))));dr_release(spare);dr_release(suffix);return__dream_return_0;}`,
			`(source=retained);`,
			`return__dream_string_append(&text,(useSource?source:"!"));dr_release(retained);`,
			`__dream_string_append(&text,(@entry@choose(1,"edit:")?source:"!"));`,
		}, "outer:left-borrowed\nouter:inner:left-\nouter:inner:left-local\nouter:inner:left-!\nleft-!\nleft-rebound\nedit:copy-borrowed\nborrowed\n", 8,
			`dr_release(source);`, `dr_release(fallback);`, `__dream_string_append_owned(&text,`)
	})

	t.Run("conditional_identity_append_return_cleanup", func(t *testing.T) {
		// Three qualified returns release their old destination, spare and suffix.
		// Each control releases its old destination. The statement releases both
		// versions of echo. Five joins and two conservative locals survive.
		checkStorageOwnershipWithModule(t, "conditional_identity_append_return_cleanup.dr", 13, []string{
			`{constchar*__dream_return_0=__dream_string_append(&text,(@entry@choose(first,"outer:")?@module@borrowed(suffix):(@entry@choose(second,spare)?@module@borrowed(text):"!")));dr_release(spare);dr_release(suffix);return__dream_return_0;}`,
			`return__dream_string_append(&text,(useCall?@module@observed(retained):"!"));dr_release(retained);`,
			`__dream_string_append(&text,(1?@module@borrowed(text):"!"));`,
		}, "outer:left-seed\nouter:inner:left-left-\nouter:inner:left-!\nleft-!\nobserved:left-kept\nechoecho\n", 7, importBorrowedCallees,
			`__dream_string_append_owned(&text,`)
	})

	t.Run("conditional_identity_parameter_append_return_cleanup", func(t *testing.T) {
		// Three qualified returns each release the old destination and two
		// other locals. The rebound controls release only their old destinations.
		// The caller releases its backing, leaving five joins and two rebound locals.
		checkStorageOwnershipWithModule(t, "conditional_identity_parameter_append_return_cleanup.dr", 12, []string{
			`{constchar*__dream_return_0=__dream_string_append(&text,(@entry@choose(first,label)?@module@borrowed(source):(@entry@choose(second,spare)?@module@borrowed(fallback):"!")));dr_release(spare);dr_release(label);return__dream_return_0;}`,
			`(source=retained);`,
			`return__dream_string_append(&text,(useSource?@module@borrowed(source):"!"));dr_release(retained);`,
			`dr_console_writeln(backing);dr_release(absent);dr_release(backing);`,
		}, "outer:left-seed\nouter:inner:left-\nouter:inner:left-!\nleft-!\nleft-rebound\nseed\n", 7, importBorrowedCallees,
			`dr_release(source);`, `dr_release(fallback);`, `__dream_string_append_owned(&text,`)
	})

	t.Run("identity_parameter_append_return_cleanup", func(t *testing.T) {
		// Three qualified calls each release the old destination and two locals.
		// The rebound call releases only its old destination, and the caller
		// releases its backing. Four joins and the rebound local survive.
		checkStorageOwnershipWithModule(t, "identity_parameter_append_return_cleanup.dr", 11, []string{
			`{constchar*__dream_return_0=__dream_string_append(&text,@module@borrowed(source));dr_release(inner);dr_release(outer);return__dream_return_0;}`,
			`(source=retained);`,
			`return__dream_string_append(&text,@module@borrowed(source));dr_release(retained);`,
			`dr_console_writeln(backing);dr_release(absent);dr_release(backing);`,
		}, "left-seed\nleft-\nleft-seed\nleft-rebound\nseed\n", 5, importBorrowedCallees,
			`dr_release(source);`, `__dream_string_append_owned(&text,`)
	})

	t.Run("owned_factory_operand", func(t *testing.T) {
		checkStorageOwnership(t, "owned_call_append.dr", 30012, []string{
			`{constchar*dreamOwnedArgument0=@entry@factory();__dream_string_append(&text,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`{constchar*dreamOwnedArgument1=@entry@clone(__dream_string_assign(&changed,"new"),(count++));__dream_string_append(&changed,dreamOwnedArgument1);dr_release((void*)dreamOwnedArgument1);}`,
			`{constchar*dreamOwnedArgument1=@entry@absent();__dream_string_append(&empty,dreamOwnedArgument1);dr_release((void*)dreamOwnedArgument1);}`,
			`{constchar*dreamOwnedArgument1=@entry@factory();__dream_string_append(&fromNull,dreamOwnedArgument1);dr_release((void*)dreamOwnedArgument1);}`,
			`{constchar*dreamOwnedArgument1=@entry@clone(dreamOwnedArgument0,0);__dream_string_append(&fromNull,dreamOwnedArgument1);dr_release((void*)dreamOwnedArgument1);}`,
			`__dream_string_append(&alias,@entry@borrowed(alias));`,
		}, "A+B\nnewnew\n1\n[]\nB\nB BB B\nBB B\n", true)
	})

	t.Run("returned_join_operand", func(t *testing.T) {
		// Five releases per repeated append, plus seven for the replacement
		// and borrowed self-append through cleanup of changed.
		checkStorageOwnership(t, "owned_returned_join_append.dr", 50007, []string{
			`return__dream_string_append_owned(&result,@entry@owned());`,
			`{constchar*dreamOwnedArgument0=@entry@joined("",0);__dream_string_append(&text,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`{constchar*dreamOwnedArgument0=@entry@joined(__dream_string_assign(&changed,"new"),(count++));__dream_string_append(&changed,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`__dream_string_append(&changed,@entry@borrowed(changed));`,
		}, "A+B\nnewnewB\n1\nnewnewBnewnewB\n", true)
	})

	withIdentityJoinImports := func(program string) (string, string) {
		helpers, exercise, _ := strings.Cut(program, "func void exercise()")
		exercise = strings.NewReplacer("joined(", "labels.joined(",
			"joinedTwice(", "labels.joinedTwice(", "joinedThrice(", "labels.joinedThrice(",
			"joinedFourTimes(", "labels.joinedFourTimes(",
			"joinedFiveTimes(", "labels.joinedFiveTimes(",
			"borrowed(", "labels.borrowed(", "showText(", "labels.showText(",
			"view(", "labels.view(", "viewExtra(", "labels.viewExtra(").Replace(exercise)
		return "import labels;\nfunc void exercise()" + exercise,
			"module labels;\n" + strings.ReplaceAll(helpers, "\nfunc ", "\nexport func ")
	}

	t.Run("borrowed_identity_join_operand", func(t *testing.T) {
		// Four releases per repeated append, one for backing, six for changed
		// (including its argument replacement and self-append), and three for empty.
		checkStorageOwnershipWithModule(t, "owned_identity_parameter_append.dr", 40010, []string{
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`{constchar*dreamOwnedArgument0=@module@joined(backing,0);__dream_string_append(&text,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`{constchar*dreamOwnedArgument0=@module@joined(__dream_string_assign(&changed,"new"),(count++));__dream_string_append(&changed,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`__dream_string_append(&changed,@module@borrowed(changed));`,
			`{constchar*dreamOwnedArgument0=@module@joined(absent,0);__dream_string_append(&empty,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
		}, "start-left-seed\nnewleft-new\n1\nnewleft-newnewleft-new\nleft-\nseed\n", 0, withIdentityJoinImports)
	})

	t.Run("second_borrowed_identity_join_operand", func(t *testing.T) {
		// Six releases per repeated append, seven for changed (including the
		// replacement), five for the empty destination, and one for backing.
		checkStorageOwnershipWithModule(t, "owned_second_identity_join_append.dr", 60013, []string{
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`return__dream_string_append_owned(&target,@module@joined(source,effect));`,
			`{constchar*dreamOwnedArgument0=@module@joinedTwice(backing,0);__dream_string_append(&text,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`{constchar*dreamOwnedArgument0=@module@joinedTwice(__dream_string_assign(&changed,"new"),(count++));__dream_string_append(&changed,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`{constchar*dreamOwnedArgument0=@module@joinedTwice(absent,0);__dream_string_append(&empty,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`(i<1);__dream_string_append(&slot,@module@joinedTwice(source,0)))`,
			`{constchar*dreamOwnedArgument0=@module@joinedThrice(source);__dream_string_append(&slot,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
		}, "start-outer-left-seed\nnewouter-left-new\n1\nouter-left-\nseed\n", 0, withIdentityJoinImports)
	})

	t.Run("third_borrowed_identity_join_operand", func(t *testing.T) {
		// Eight releases per repeated append, nine for changed (including the
		// replacement), seven for the empty destination, and one for backing.
		checkStorageOwnershipWithModule(t, "owned_third_identity_join_append.dr", 80017, []string{
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`return__dream_string_append_owned(&target,@module@joined(source,effect));`,
			`return__dream_string_append_owned(&target,@module@joinedTwice(source,effect));`,
			`{constchar*dreamOwnedArgument0=@module@joinedThrice(backing,0);__dream_string_append(&text,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`{constchar*dreamOwnedArgument0=@module@joinedThrice(__dream_string_assign(&changed,"new"),(count++));__dream_string_append(&changed,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`{constchar*dreamOwnedArgument0=@module@joinedThrice(absent,0);__dream_string_append(&empty,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`(i<1);__dream_string_append(&slot,@module@joinedThrice(source,0)))`,
			`dr_console_writeln(__dream_string_append_owned(&slot,@module@joinedThrice(source,0)));`,
			`{constchar*dreamOwnedArgument0=@module@joinedFourTimes(source);__dream_string_append(&slot,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
		}, "start-third-outer-left-seed\nnewthird-outer-left-new\n1\nthird-outer-left-\nseed\n", 0, withIdentityJoinImports)
	})

	t.Run("fourth_borrowed_identity_join_operand", func(t *testing.T) {
		// Ten releases per repeated append, eleven for changed (including
		// argument replacement), nine for the empty destination, and one for backing.
		checkStorageOwnershipWithModule(t, "owned_fourth_identity_join_append.dr", 100021, []string{
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`return__dream_string_append_owned(&target,@module@joined(source,effect));`,
			`return__dream_string_append_owned(&target,@module@joinedTwice(source,effect));`,
			`return__dream_string_append_owned(&target,@module@joinedThrice(source,effect));`,
			`{constchar*dreamOwnedArgument0=@module@joinedFourTimes(backing,0);__dream_string_append(&text,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`{constchar*dreamOwnedArgument0=@module@joinedFourTimes(__dream_string_assign(&changed,"new"),(count++));__dream_string_append(&changed,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`{constchar*dreamOwnedArgument0=@module@joinedFourTimes(absent,0);__dream_string_append(&empty,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`(i<1);__dream_string_append(&slot,@module@joinedFourTimes(source,0)))`,
			`dr_console_writeln(__dream_string_append_owned(&slot,@module@joinedFourTimes(source,0)));`,
			`__dream_string_append(&slot,@module@joinedFiveTimes(source));`,
		}, "start-fourth-third-outer-left-seed\nnewfourth-third-outer-left-new\n1\nfourth-third-outer-left-\nseed\n", 0, withIdentityJoinImports)
	})

	t.Run("borrowed_identity_join_initializer", func(t *testing.T) {
		// Six releases per repeated initializer and target update, six for
		// changed, seven for alias and the header, four for empty and fromNull,
		// and one for backing.
		checkStorageOwnershipWithModule(t, "owned_identity_parameter_append_initializer.dr", 60018, []string{
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`snapshot=dream_string_copy(__dream_string_append_owned(&text,@module@joined(backing,0)));`,
			`__dream_string_append(&text,"!");`, `dr_release(snapshot);}`,
			`constchar*snapshot=dream_string_copy(__dream_string_append_owned(&changed,@module@joined(__dream_string_assign(&changed,"new"),(count++))));`,
			`borrowedCopy=dream_string_copy(__dream_string_append(&alias,@module@borrowed(alias)));`,
			`header=dream_string_copy(__dream_string_append_owned(&alias,@module@joined(backing,0)));`,
			`}dr_release(header);}`,
			`fromNull=dream_string_copy(__dream_string_append_owned(&empty,@module@joined(absent,0)));`,
		}, "start-left-seed\nstart-left-seed!\nnewleft-new\n1\nnewleft-new\nsamesame\nsamesameleft-seed\nleft-\nseed\n", 0, withIdentityJoinImports)
	})

	t.Run("second_borrowed_identity_join_initializer", func(t *testing.T) {
		// Eight releases per repeated snapshot and target update, eight
		// for changed, seven for the header, six for empty, and one for backing.
		checkStorageOwnershipWithModule(t, "owned_second_identity_join_initializer.dr", 80022, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`return__dream_string_append_owned(&target,@module@joined(source,effect));`,
			`snapshot=dream_string_copy(__dream_string_append_owned(&text,@module@joinedTwice(backing,0)));`,
			`__dream_string_append(&text,"!");`, `dr_console_writeln(snapshot);dr_release(snapshot);}`,
			`constchar*snapshot=dream_string_copy(__dream_string_append_owned(&changed,@module@joinedTwice(__dream_string_assign(&changed,"new"),(count++))));`,
			`header=dream_string_copy(__dream_string_append_owned(&headerTarget,@module@joinedTwice(backing,0)));`,
			`}dr_release(header);}`,
			`fromNull=dream_string_copy(__dream_string_append_owned(&empty,@module@joinedTwice(absent,0)));`,
			`borrowedCopy=dream_string_copy(__dream_string_append(&slot,@module@borrowed(source)));`,
			`deeper=dream_string_copy(__dream_string_append_owned(&slot,@module@joinedThrice(source)));`,
		}, "start-outer-left-seed\nstart-outer-left-seed!\nnewouter-left-new\n1\nnewouter-left-new\nheader-outer-left-seed\nouter-left-\nseed\n", 0, withIdentityJoinImports)
	})

	t.Run("third_borrowed_identity_join_initializer", func(t *testing.T) {
		// Ten releases per repeated snapshot and target update, ten
		// for changed, nine for the header, eight for empty, and one for backing.
		checkStorageOwnershipWithModule(t, "owned_third_identity_join_initializer.dr", 100028, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`return__dream_string_append_owned(&target,@module@joined(source,effect));`,
			`return__dream_string_append_owned(&target,@module@joinedTwice(source,effect));`,
			`snapshot=dream_string_copy(__dream_string_append_owned(&text,@module@joinedThrice(backing,0)));`,
			`__dream_string_append(&text,"!");`, `dr_console_writeln(snapshot);dr_release(snapshot);}`,
			`constchar*snapshot=dream_string_copy(__dream_string_append_owned(&changed,@module@joinedThrice(__dream_string_assign(&changed,"new"),(count++))));`,
			`header=dream_string_copy(__dream_string_append_owned(&headerTarget,@module@joinedThrice(backing,0)));`,
			`}dr_release(header);}`,
			`fromNull=dream_string_copy(__dream_string_append_owned(&empty,@module@joinedThrice(absent,0)));`,
			`borrowedCopy=dream_string_copy(__dream_string_append(&slot,@module@borrowed(source)));`,
			`deeper=dream_string_copy(__dream_string_append_owned(&slot,@module@joinedFourTimes(source)));`,
		}, "start-third-outer-left-seed\nstart-third-outer-left-seed!\nnewthird-outer-left-new\n1\nnewthird-outer-left-new\nheader-third-outer-left-seed\nthird-outer-left-\nseed\n", 0, withIdentityJoinImports)
	})

	t.Run("fourth_borrowed_identity_join_initializer", func(t *testing.T) {
		// Twelve releases per repeated snapshot and target update, twelve
		// for changed, eleven for the header, ten for empty, and one for backing.
		checkStorageOwnershipWithModule(t, "owned_fourth_identity_join_initializer.dr", 120034, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`return__dream_string_append_owned(&target,@module@joined(source,effect));`,
			`return__dream_string_append_owned(&target,@module@joinedTwice(source,effect));`,
			`return__dream_string_append_owned(&target,@module@joinedThrice(source,effect));`,
			`snapshot=dream_string_copy(__dream_string_append_owned(&text,@module@joinedFourTimes(backing,0)));`,
			`__dream_string_append(&text,"!");`, `dr_console_writeln(snapshot);dr_release(snapshot);}`,
			`constchar*snapshot=dream_string_copy(__dream_string_append_owned(&changed,@module@joinedFourTimes(__dream_string_assign(&changed,"new"),(count++))));`,
			`header=dream_string_copy(__dream_string_append_owned(&headerTarget,@module@joinedFourTimes(backing,0)));`,
			`}dr_release(header);}`,
			`fromNull=dream_string_copy(__dream_string_append_owned(&empty,@module@joinedFourTimes(absent,0)));`,
			`borrowedCopy=dream_string_copy(__dream_string_append(&slot,@module@borrowed(source)));`,
			`deeper=dream_string_copy(__dream_string_append(&slot,@module@joinedFiveTimes(source)));`,
		}, "start-fourth-third-outer-left-seed\nstart-fourth-third-outer-left-seed!\nnewfourth-third-outer-left-new\n1\nnewfourth-third-outer-left-new\nheader-fourth-third-outer-left-seed\nfourth-third-outer-left-\nseed\n", 0, withIdentityJoinImports)
	})

	t.Run("borrowed_identity_join_console", func(t *testing.T) {
		// Four releases per repeated append, five each for target and changed,
		// three for empty, two for alias, and one for backing.
		checkStorageOwnershipWithModule(t, "owned_identity_parameter_append_console.dr", 40016, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`dr_console_write(__dream_string_append_owned(&text,@module@joined("",0)));`,
			`dr_console_write(__dream_string_append_owned(&target,@module@joined(backing,0)));`,
			`__dream_string_append(&target,"!");`, `dr_console_writeln(target);`,
			`dr_console_writeln(__dream_string_append_owned(&changed,@module@joined(__dream_string_assign(&changed,"new"),(count++))));`,
			`dr_console_write(__dream_string_append_owned(&empty,@module@joined(absent,0)));`,
			`dr_console_writeln(__dream_string_append(&alias,@module@borrowed(alias)));`,
		}, "prefix-seed|\nprefix-seed!\nnewnew\n1\nnewnew\n[]\nsamesame\nsamesame\nseed\n", 0, withIdentityJoinImports)
	})

	t.Run("second_borrowed_identity_join_console", func(t *testing.T) {
		// Seven releases each for target and changed, five for empty, and one for backing.
		checkStorageOwnershipWithModule(t, "owned_second_identity_join_console.dr", 20, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`return__dream_string_append_owned(&target,@module@joined(source,effect));`,
			`dr_console_write(__dream_string_append_owned(&target,@module@joinedTwice(backing,0)));`,
			`__dream_string_append(&target,"!");`, `dr_console_writeln(target);`,
			`dr_console_writeln(__dream_string_append_owned(&changed,@module@joinedTwice(__dream_string_assign(&changed,"new"),(count++))));`,
			`dr_console_write(__dream_string_append_owned(&empty,@module@joinedTwice(absent,0)));`,
			`dr_console_write(__dream_string_append(&slot,@module@borrowed(source)));`,
			`dr_console_writeln(__dream_string_append_owned(&slot,@module@joinedThrice(source)));`,
		}, "start-outer-left-seed|\nstart-outer-left-seed!\nnewouter-left-new\n1\nnewouter-left-new\n[outer-left-]\nseed\n", 0, withIdentityJoinImports)
	})

	t.Run("third_borrowed_identity_join_console", func(t *testing.T) {
		// Nine releases each for target and changed, seven for empty, and one for backing.
		checkStorageOwnershipWithModule(t, "owned_third_identity_join_console.dr", 26, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`return__dream_string_append_owned(&target,@module@joined(source,effect));`,
			`return__dream_string_append_owned(&target,@module@joinedTwice(source,effect));`,
			`dr_console_write(__dream_string_append_owned(&target,@module@joinedThrice(backing,0)));`,
			`__dream_string_append(&target,"!");`, `dr_console_writeln(target);`,
			`dr_console_writeln(__dream_string_append_owned(&changed,@module@joinedThrice(__dream_string_assign(&changed,"new"),(count++))));`,
			`dr_console_write(__dream_string_append_owned(&empty,@module@joinedThrice(absent,0)));`,
			`dr_console_write(__dream_string_append(&slot,@module@borrowed(source)));`,
			`dr_console_writeln(__dream_string_append_owned(&slot,@module@joinedFourTimes(source)));`,
		}, "start-third-outer-left-seed|\nstart-third-outer-left-seed!\nnewthird-outer-left-new\n1\nnewthird-outer-left-new\n[third-outer-left-]\nseed\n", 0, withIdentityJoinImports)
	})

	t.Run("fourth_borrowed_identity_join_console", func(t *testing.T) {
		// Eleven releases each for target and changed, nine for empty, and one for backing.
		checkStorageOwnershipWithModule(t, "owned_fourth_identity_join_console.dr", 32, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`return__dream_string_append_owned(&target,@module@joined(source,effect));`,
			`return__dream_string_append_owned(&target,@module@joinedTwice(source,effect));`,
			`return__dream_string_append_owned(&target,@module@joinedThrice(source,effect));`,
			`dr_console_write(__dream_string_append_owned(&target,@module@joinedFourTimes(backing,0)));`,
			`__dream_string_append(&target,"!");`, `dr_console_writeln(target);`,
			`dr_console_writeln(__dream_string_append_owned(&changed,@module@joinedFourTimes(__dream_string_assign(&changed,"new"),(count++))));`,
			`dr_console_write(__dream_string_append_owned(&empty,@module@joinedFourTimes(absent,0)));`,
			`dr_console_write(__dream_string_append(&slot,@module@borrowed(source)));`,
			`dr_console_writeln(__dream_string_append(&slot,@module@joinedFiveTimes(source)));`,
		}, "start-fourth-third-outer-left-seed|\nstart-fourth-third-outer-left-seed!\nnewfourth-third-outer-left-new\n1\nnewfourth-third-outer-left-new\n[fourth-third-outer-left-]\nseed\n", 0, withIdentityJoinImports)
	})

	t.Run("borrowed_identity_join_wrapper_append", func(t *testing.T) {
		// Four releases per repeated append, five each for target and changed,
		// three each for empty and fallback, two for alias, and one for backing.
		// The extra-statement wrapper leaves its factory operand live.
		checkStorageOwnershipWithModule(t, "owned_identity_parameter_append_wrapper.dr", 40019, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`@module@showText(__dream_string_append_owned(&text,@module@joined("",0)));`,
			`@module@showText(__dream_string_append_owned(&target,@module@joined(backing,0)));`,
			`__dream_string_append(&target,"!");`, `dr_console_writeln(target);`,
			`@module@view(__dream_string_append_owned(&changed,@module@joined(__dream_string_assign(&changed,"new"),(count++))));`,
			`@module@showText(__dream_string_append_owned(&empty,@module@joined(absent,0)));`,
			`@module@view(__dream_string_append(&alias,@module@borrowed(alias)));`,
			`@module@viewExtra(__dream_string_append(&fallback,@module@joined(backing,0)));`,
		}, "start-seed|\nstart-seed!\nnewnew\n1\nnewnew\n[]\nsamesame\nsamesame\nkeep-seed\nextra\nkeep-seed\nseed\n", 1, withIdentityJoinImports)
	})

	t.Run("second_borrowed_identity_join_wrapper_append", func(t *testing.T) {
		// Seven releases each for target and changed, five for empty, and one for backing.
		checkStorageOwnershipWithModule(t, "owned_second_identity_join_wrapper.dr", 20, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`return__dream_string_append_owned(&target,@module@joined(source,effect));`,
			`@module@showText(__dream_string_append_owned(&target,@module@joinedTwice(backing,0)));`,
			`__dream_string_append(&target,"!");`, `dr_console_writeln(target);`,
			`@module@view(__dream_string_append_owned(&changed,@module@joinedTwice(__dream_string_assign(&changed,"new"),(count++))));`,
			`@module@showText(__dream_string_append_owned(&empty,@module@joinedTwice(absent,0)));`,
			`@module@showText(__dream_string_append(&slot,@module@borrowed(source)));`,
			`@module@view(__dream_string_append_owned(&slot,@module@joinedThrice(source)));`,
			`@module@viewExtra(__dream_string_append(&slot,@module@joinedTwice(source,0)));`,
		}, "start-outer-left-seed|\nstart-outer-left-seed!\nnewouter-left-new\n1\nnewouter-left-new\n[outer-left-]\nseed\n", 0, withIdentityJoinImports)
	})

	t.Run("third_borrowed_identity_join_wrapper_append", func(t *testing.T) {
		// Nine releases each for target and changed, seven for empty, and one for backing.
		checkStorageOwnershipWithModule(t, "owned_third_identity_join_wrapper.dr", 26, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`return__dream_string_append_owned(&target,@module@joined(source,effect));`,
			`return__dream_string_append_owned(&target,@module@joinedTwice(source,effect));`,
			`@module@showText(__dream_string_append_owned(&target,@module@joinedThrice(backing,0)));`,
			`__dream_string_append(&target,"!");`, `dr_console_writeln(target);`,
			`@module@view(__dream_string_append_owned(&changed,@module@joinedThrice(__dream_string_assign(&changed,"new"),(count++))));`,
			`@module@showText(__dream_string_append_owned(&empty,@module@joinedThrice(absent,0)));`,
			`@module@showText(__dream_string_append(&slot,@module@borrowed(source)));`,
			`@module@view(__dream_string_append_owned(&slot,@module@joinedFourTimes(source)));`,
			`@module@viewExtra(__dream_string_append(&slot,@module@joinedThrice(source,0)));`,
		}, "start-third-outer-left-seed|\nstart-third-outer-left-seed!\nnewthird-outer-left-new\n1\nnewthird-outer-left-new\n[third-outer-left-]\nseed\n", 0, withIdentityJoinImports)
	})

	t.Run("fourth_borrowed_identity_join_wrapper_append", func(t *testing.T) {
		// Eleven releases each for target and changed, nine for empty, and one for backing.
		checkStorageOwnershipWithModule(t, "owned_fourth_identity_join_wrapper.dr", 32, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`@module@showText(__dream_string_append_owned(&target,@module@joinedFourTimes(backing,0)));`,
			`__dream_string_append(&target,"!");`, `dr_console_writeln(target);`,
			`@module@view(__dream_string_append_owned(&changed,@module@joinedFourTimes(__dream_string_assign(&changed,"new"),(count++))));`,
			`@module@showText(__dream_string_append_owned(&empty,@module@joinedFourTimes(absent,0)));`,
			`@module@showText(__dream_string_append(&slot,@module@borrowed(source)));`,
			`@module@view(__dream_string_append(&slot,@module@joinedFiveTimes(source)));`,
			`@module@viewExtra(__dream_string_append(&slot,@module@joinedFourTimes(source,0)));`,
		}, "start-fourth-third-outer-left-seed|\nstart-fourth-third-outer-left-seed!\nnewfourth-third-outer-left-new\n1\nnewfourth-third-outer-left-new\n[fourth-third-outer-left-]\nseed\n", 0, withIdentityJoinImports)
	})

	withReturnImports := func(program string) (string, string) {
		entry, module := withIdentityJoinImports(program)
		entry = strings.NewReplacer("combine(", "labels.combine(",
			"combineEmpty(", "labels.combineEmpty(").Replace(entry)
		return entry, module
	}

	t.Run("borrowed_identity_join_return", func(t *testing.T) {
		// The three returns release four, five, and two allocations.
		// Caller cleanup and replacement release three more, and Console.Write
		// releases the combineEmpty join. The two combine results remain live.
		checkStorageOwnershipWithModule(t, "owned_identity_parameter_append_return.dr", 15, []string{
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`{constchar*__dream_return_0=__dream_string_append_owned(&target,@module@joined(__dream_string_assign(&target,"new"),@module@mark()));dr_release(spare);return__dream_return_0;}`,
			`{constchar*__dream_return_0=__dream_string_append_owned(&target,@module@joined(spare,0));dr_release(spare);return__dream_return_0;}`,
			`return__dream_string_append_owned(&target,@module@joined(suffix,0));`,
			`snapshot=dream_string_copy(@module@combine(backing,0));`,
			`dr_console_writeln(@module@combine(backing,1));`,
			ownedArgumentBlock("@module@combineEmpty(absent)", "dr_console_write", "dreamOwnedArgument0"),
		}, "start-seed\nstart-seed!\nonce\nnewnew\n[]\nseed\n", 2, withReturnImports, `dr_release(suffix);`)
	})

	t.Run("second_borrowed_identity_join_return", func(t *testing.T) {
		// The three returns release six, seven, and four allocations.
		// Console.Write releases the combineEmpty join. Caller cleanup and
		// replacement release three more; the two combine results reach shutdown.
		checkStorageOwnershipWithModule(t, "owned_second_identity_join_return.dr", 21, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`return__dream_string_append_owned(&target,@module@joined(source,effect));`,
			`{constchar*__dream_return_0=__dream_string_append_owned(&target,@module@joinedTwice(__dream_string_assign(&target,"new"),@module@mark()));dr_release(spare);return__dream_return_0;}`,
			`{constchar*__dream_return_0=__dream_string_append_owned(&target,@module@joinedTwice(spare,0));dr_release(spare);return__dream_return_0;}`,
			`return__dream_string_append_owned(&target,@module@joinedTwice(suffix,0));`,
			`return__dream_string_append_owned(&slot,@module@joinedThrice(source));`,
			`snapshot=dream_string_copy(@module@combine(backing,0));`,
			ownedArgumentBlock("@module@combineEmpty(absent)", "dr_console_write", "dreamOwnedArgument0"),
		}, "start-outer-left-seed\nstart-outer-left-seed!\nonce\nnewouter-left-new\n[outer-left-]\nseed\n", 2, withReturnImports)
	})

	t.Run("third_borrowed_identity_join_return", func(t *testing.T) {
		// The three returns release eight, nine, and six allocations.
		// Console.Write releases the combineEmpty join. Caller cleanup and
		// replacement release three more; the two combine results reach shutdown.
		checkStorageOwnershipWithModule(t, "owned_third_identity_join_return.dr", 27, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`return__dream_string_append_owned(&target,@module@joined(source,effect));`,
			`return__dream_string_append_owned(&target,@module@joinedTwice(source,effect));`,
			`{constchar*__dream_return_0=__dream_string_append_owned(&target,@module@joinedThrice(__dream_string_assign(&target,"new"),@module@mark()));dr_release(spare);return__dream_return_0;}`,
			`{constchar*__dream_return_0=__dream_string_append_owned(&target,@module@joinedThrice(spare,0));dr_release(spare);return__dream_return_0;}`,
			`return__dream_string_append_owned(&target,@module@joinedThrice(suffix,0));`,
			`return__dream_string_append_owned(&slot,@module@joinedFourTimes(source));`,
			`snapshot=dream_string_copy(@module@combine(backing,0));`,
			ownedArgumentBlock("@module@combineEmpty(absent)", "dr_console_write", "dreamOwnedArgument0"),
			`dr_console_writeln(backing);dr_release(absent);dr_release(snapshot);dr_release(backing);`,
		}, "start-third-outer-left-seed\nstart-third-outer-left-seed!\nonce\nnewthird-outer-left-new\n[third-outer-left-]\nseed\n", 2, withReturnImports)
	})

	t.Run("fourth_borrowed_identity_join_return", func(t *testing.T) {
		withImports := func(program string) (string, string) {
			factories, entry, _ := strings.Cut(program, "func int mark()")
			entry = strings.NewReplacer("joinedFourTimes(", "labels.joinedFourTimes(",
				"joinedFiveTimes(", "labels.joinedFiveTimes(").Replace(entry)
			return "import labels;\nfunc int mark()" + entry,
				"module labels;\n" + strings.ReplaceAll(factories, "\nfunc string ", "\nexport func string ")
		}
		// The three returns release ten, eleven, and eight allocations.
		// Caller cleanup and replacement release three more. The three
		// returned fifth joins reach shutdown.
		checkStorageOwnershipWithModule(t, "owned_fourth_identity_join_return.dr", 32, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`return__dream_string_append(&result,@module@borrowed(source));`,
			`{constchar*__dream_return_0=__dream_string_append_owned(&target,@module@joinedFourTimes(__dream_string_assign(&target,"new"),@entry@mark()));dr_release(spare);return__dream_return_0;}`,
			`{constchar*__dream_return_0=__dream_string_append_owned(&target,@module@joinedFourTimes(spare,0));dr_release(spare);return__dream_return_0;}`,
			`return__dream_string_append_owned(&target,@module@joinedFourTimes(suffix,0));`,
			`return__dream_string_append_owned(&target,@module@joinedFourTimes(source,0));`,
			`return__dream_string_append(&slot,@module@joinedFiveTimes(source));`,
			`snapshot=dream_string_copy(@entry@combine(backing,0));`,
			`dr_console_write(@entry@combineEmpty(absent));`,
			`dr_console_writeln(backing);dr_release(absent);dr_release(snapshot);dr_release(backing);`,
		}, "start-fourth-third-outer-left-seed\nstart-fourth-third-outer-left-seed!\nonce\nnewfourth-third-outer-left-new\n[fourth-third-outer-left-]\nseed\n", 3, withImports)
	})

	t.Run("conditional_fourth_borrowed_identity_join_return", func(t *testing.T) {
		withImports := func(program string) (string, string) {
			factories, entry, _ := strings.Cut(program, "func bool choose(")
			entry = strings.NewReplacer("joinedFourth(", "labels.joinedFourth(",
				"joinedRight(", "labels.joinedRight(", "borrowed(", "labels.borrowed(").Replace(entry)
			return "import labels;\nfunc bool choose(" + entry,
				"module labels;\n" + strings.ReplaceAll(factories, "\nfunc string ", "\nexport func string ")
		}
		// The four returns release ten, eleven, eight, and one allocation.
		// Caller cleanup and replacement release another three. All four
		// returned concatenations reach shutdown.
		checkStorageOwnershipWithModule(t, "owned_conditional_fourth_identity_join_return.dr", 33, []string{
			`{constchar*__dream_return_0=__dream_string_append_owned(&target,(@entry@choose(replace)?@module@joinedFourth(__dream_string_assign(&target,"new-"),@entry@mark("left")):@module@joinedRight(spare,@entry@mark("right"))));dr_release(spare);return__dream_return_0;}`,
			`return__dream_string_append_owned(&target,(first?@module@joinedFourth(suffix,0):@module@joinedRight(suffix,0)));`,
			`return(first?__dream_string_append_owned(&slot,@module@joinedFourth(source,0)):__dream_string_append(&slot,@module@borrowed(source)));`,
			`snapshot=dream_string_copy(@entry@combine(backing,0));`,
			`dr_console_writeln(backing);dr_release(absent);dr_release(snapshot);dr_release(backing);`,
		}, "choose\nright\nstart-right-third-outer-left-seed\nstart-right-third-outer-left-seed!\n"+
			"choose\nleft\nnew-fourth-third-outer-left-new-\n[right-third-outer-left-]\nfallback-seed\nseed\n", 4, withImports)
	})

	t.Run("mixed_fourth_borrowed_identity_join_return", func(t *testing.T) {
		withImports := func(program string) (string, string) {
			factories, entry, _ := strings.Cut(program, "func bool choose(")
			entry = strings.NewReplacer("joinedFourth(", "labels.joinedFourth(",
				"borrowed(", "labels.borrowed(", "unproven(", "labels.unproven(").Replace(entry)
			return "import labels;\nfunc bool choose(" + entry,
				"module labels;\n" + strings.ReplaceAll(factories, "\nfunc string ", "\nexport func string ")
		}
		// The returns release two, eleven, one, nine, and one allocation.
		// Caller replacement and cleanup release three more.
		checkStorageOwnershipWithModule(t, "owned_mixed_fourth_identity_join_return.dr", 27, []string{
			`{constchar*__dream_return_0=(@entry@choose(first)?__dream_string_append_owned(&target,@module@joinedFourth(__dream_string_assign(&target,"new-"),@entry@mark())):__dream_string_append(&target,@module@borrowed(spare)));dr_release(spare);return__dream_return_0;}`,
			`return(first?__dream_string_append(&target,@module@borrowed(target)):__dream_string_append_owned(&target,@module@joinedFourth(suffix,0)));`,
			`return__dream_string_append(&target,(first?@module@joinedFourth(suffix,0):@module@unproven(suffix,first)));`,
			`snapshot=dream_string_copy(@entry@combine(backing,0));`,
			`dr_console_writeln(backing);dr_release(absent);dr_release(snapshot);dr_release(backing);`,
		}, "choose\nstart-seed\nstart-seed!\nchoose\nfactory\nnew-fourth-third-outer-left-new-\n"+
			"again-again-\nagain-fourth-third-outer-left-\nfallback-seed\nseed\n", 5, withImports)
	})

	t.Run("nested_join_operand", func(t *testing.T) {
		// Seven releases per append, plus one for the argument's replacement
		// and one for the borrowed self-append.
		checkStorageOwnership(t, "owned_nested_join_append.dr", 70009, []string{
			`return__dream_string_append_owned(&result,@entry@owned());`,
			`return__dream_string_append_owned(&outer,@entry@joined("inner-"));`,
			`{constchar*dreamOwnedArgument0=@entry@nested("outer-",0);__dream_string_append(&text,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`{constchar*dreamOwnedArgument0=@entry@nested(__dream_string_assign(&changed,"new"),(count++));__dream_string_append(&changed,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`__dream_string_append(&changed,@entry@borrowed(changed));`,
		}, "A+outer-inner-B\nnewnewinner-B\n1\nnewnewinner-Bnewnewinner-B\n", true)
	})

	t.Run("triple_join_operand", func(t *testing.T) {
		// Nine releases per append, plus one for the argument's replacement
		// and one for the borrowed self-append.
		checkStorageOwnership(t, "owned_triple_join_append.dr", 90011, []string{
			`return__dream_string_append_owned(&third,@entry@nested());`,
			`{constchar*dreamOwnedArgument0=@entry@extended("third-",0);__dream_string_append(&text,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`{constchar*dreamOwnedArgument0=@entry@extended(__dream_string_assign(&changed,"new"),(count++));__dream_string_append(&changed,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`__dream_string_append(&changed,@entry@borrowed(changed));`,
		}, "A+third-outer-inner-B\nnewnewouter-inner-B\n1\nnewnewouter-inner-Bnewnewouter-inner-B\n", true)
	})

	t.Run("fourth_join_operand", func(t *testing.T) {
		// Eleven releases per append, plus one for the argument's replacement
		// and one for the borrowed self-append.
		checkStorageOwnershipWithModule(t, "owned_fourth_join_append.dr", 110013, []string{
			`return__dream_string_append_owned(&last,@module@extended());`,
			`{constchar*dreamOwnedArgument0=@module@fourth("fourth-",0);__dream_string_append(&text,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`{constchar*dreamOwnedArgument0=@module@fourth(__dream_string_assign(&changed,"new"),(count++));__dream_string_append(&changed,dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}`,
			`__dream_string_append(&changed,@module@borrowed(changed));`,
			`__dream_string_append(&changed,@module@fifth());`,
		}, "A+fourth-third-outer-inner-B\nnewnewthird-outer-inner-B\n1\nnewnewthird-outer-inner-Bnewnewthird-outer-inner-B\n", 0, withFourthJoinImports)
	})

	t.Run("owned_factory_return", func(t *testing.T) {
		// Three direct Console calls release their original joins. The eight
		// joins from join(true) and the result from join(false) reach shutdown.
		checkStorageOwnershipWithLiveCount(t, "owned_call_append_return.dr", 32, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`return__dream_string_append_owned(&text,@entry@owned());`,
			`return__dream_string_append_owned(&text,@entry@clone(__dream_string_assign(&text,"new"),@entry@announce()));`,
			`return__dream_string_append_owned(&text,@entry@absent());`,
			`return__dream_string_append(&text,@entry@borrowed(source));`,
			`snapshot=dream_string_copy(@entry@join(1));`,
			ownedArgumentBlock("@entry@updated()", "dr_console_writeln", "dreamOwnedArgument0"),
			ownedArgumentBlock("@entry@emptyJoin()", "dr_console_write", "dreamOwnedArgument0"),
			`dr_console_writeln(@entry@join(0));`,
			ownedArgumentBlock("@entry@borrowedJoin(backing)", "dr_console_writeln", "dreamOwnedArgument0"),
		}, strings.Repeat("startowned\n", 8)+"start\nonce\nnewnew\n[]\nleftright\nright\n", 9)
	})

	t.Run("owned_factory_initializer", func(t *testing.T) {
		checkStorageOwnership(t, "owned_call_append_initializer.dr", 50013, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`snapshot=dream_string_copy(__dream_string_append_owned(&text,@entry@factory()));`,
			`__dream_string_append(&text,"!");`, `dr_release(snapshot);}`,
			`postAssignment=dream_string_copy(__dream_string_append_owned(&changed,@entry@clone(__dream_string_assign(&changed,"new"),(count++))));`,
			`emptyCopy=dream_string_copy(__dream_string_append_owned(&empty,@entry@absent()));`,
			`borrowedCopy=dream_string_copy(__dream_string_append(&alias,@entry@borrowed(alias)));`,
			`header=dream_string_copy(__dream_string_append_owned(&alias,@entry@factory()));`,
			`}dr_release(header);}`,
		}, "AB\nAB!\nnewnew\n1\n[]\nsamesame\nsamesameB\n", true)
	})

	t.Run("returned_join_initializer", func(t *testing.T) {
		// Seven releases per iteration, plus seven for the changed slot
		// and eight for the borrowed self-append and header.
		checkStorageOwnership(t, "owned_returned_join_append_initializer.dr", 70015, []string{
			`char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;`,
			`return__dream_string_append_owned(&result,@entry@owned());`,
			`snapshot=dream_string_copy(__dream_string_append_owned(&text,@entry@joined("",0)));`,
			`__dream_string_append(&text,"!");`,
			`dr_release(snapshot);}`,
			`snapshot=dream_string_copy(__dream_string_append_owned(&changed,@entry@joined(__dream_string_assign(&changed,"new"),(count++))));`,
			`borrowedCopy=dream_string_copy(__dream_string_append(&alias,@entry@borrowed(alias)));`,
			`header=dream_string_copy(__dream_string_append_owned(&alias,@entry@joined("",0)));`,
			`}dr_release(header);}`,
		}, "A+B\nA+B!\nnewnewB\n1\nnewnewB\nsamesame\nsamesameB\n", true)
	})

	t.Run("nested_join_initializer", func(t *testing.T) {
		// Nine releases per iteration and nine for the changed slot.
		// Borrowed self-append and the header account for ten more.
		checkStorageOwnership(t, "owned_nested_join_append_initializer.dr", 90019, []string{
			`return__dream_string_append_owned(&result,@entry@owned());`,
			`return__dream_string_append_owned(&outer,@entry@joined("inner-"));`,
			`snapshot=dream_string_copy(__dream_string_append_owned(&text,@entry@nested("outer-",0)));`,
			`__dream_string_append(&text,"!");`,
			`dr_release(snapshot);}`,
			`constchar*snapshot=dream_string_copy(__dream_string_append_owned(&changed,@entry@nested(__dream_string_assign(&changed,"new"),(count++))));`,
			`borrowedCopy=dream_string_copy(__dream_string_append(&alias,@entry@borrowed(alias)));`,
			`header=dream_string_copy(__dream_string_append_owned(&alias,@entry@nested("outer-",0)));`,
			`}dr_release(header);}`,
		}, "A+outer-inner-B\nA+outer-inner-B!\nnewnewinner-B\n1\nnewnewinner-B\nsamesame\nsamesameouter-inner-B\n", true)
	})

	t.Run("triple_join_initializer", func(t *testing.T) {
		// Eleven releases per iteration and eleven for the changed destination.
		// Borrowed self-append and the header account for twelve more.
		checkStorageOwnership(t, "owned_triple_join_append_initializer.dr", 110023, []string{
			`return__dream_string_append_owned(&third,@entry@nested());`,
			`snapshot=dream_string_copy(__dream_string_append_owned(&text,@entry@extended("third-",0)));`,
			`__dream_string_append(&text,"!");`,
			`dr_release(snapshot);}`,
			`constchar*snapshot=dream_string_copy(__dream_string_append_owned(&changed,@entry@extended(__dream_string_assign(&changed,"new"),(count++))));`,
			`borrowedCopy=dream_string_copy(__dream_string_append(&alias,@entry@borrowed(alias)));`,
			`header=dream_string_copy(__dream_string_append_owned(&alias,@entry@extended("third-",0)));`,
			`}dr_release(header);}`,
		}, "A+third-outer-inner-B\nA+third-outer-inner-B!\nnewnewouter-inner-B\n1\nnewnewouter-inner-B\nsamesame\nsamesamethird-outer-inner-B\n", true)
	})

	t.Run("fourth_join_initializer", func(t *testing.T) {
		// Thirteen releases per iteration and thirteen for the changed slot.
		// Borrowed self-append and the header account for fourteen more.
		checkStorageOwnershipWithModule(t, "owned_fourth_join_append_initializer.dr", 130027, []string{
			`return__dream_string_append_owned(&last,@module@extended());`,
			`snapshot=dream_string_copy(__dream_string_append_owned(&text,@module@fourth("fourth-",0)));`,
			`__dream_string_append(&text,"!");`, `dr_release(snapshot);}`,
			`constchar*snapshot=dream_string_copy(__dream_string_append_owned(&changed,@module@fourth(__dream_string_assign(&changed,"new"),(count++))));`,
			`beyond=dream_string_copy(__dream_string_append(&changed,@module@fifth()));`,
			`borrowedCopy=dream_string_copy(__dream_string_append(&alias,@module@borrowed(alias)));`,
			`header=dream_string_copy(__dream_string_append_owned(&alias,@module@fourth("fourth-",0)));`,
			`}dr_release(header);}`,
		}, "A+fourth-third-outer-inner-B\nA+fourth-third-outer-inner-B!\nnewnewthird-outer-inner-B\n1\nnewnewthird-outer-inner-B\nsamesame\nsamesamefourth-third-outer-inner-B\n", 0, withFourthJoinImports)
	})

	t.Run("nested_join_console_append", func(t *testing.T) {
		// Seven releases per owned append, plus one for the argument's
		// destination replacement and one for the borrowed self-append.
		checkStorageOwnership(t, "owned_nested_join_append_console.dr", 16, []string{
			`return__dream_string_append_owned(&inner,@entry@owned());`,
			`return__dream_string_append_owned(&outer,@entry@joined());`,
			`dr_console_writeln(__dream_string_append_owned(&changed,@entry@nested(__dream_string_assign(&changed,"new"),(count++))));`,
			`dr_console_write(__dream_string_append_owned(&text,@entry@nested("outer-",(count++))));`,
			`dr_console_writeln(__dream_string_append(&text,@entry@borrowed(text)));`,
		}, "newnewinner-B\nnewnewinner-B\nA+outer-inner-BA+outer-inner-B\n2\nA+outer-inner-BA+outer-inner-B\nA+outer-inner-BA+outer-inner-B\n", true)
	})

	t.Run("triple_join_console_append", func(t *testing.T) {
		// Nine releases per owned append, plus one for the argument's
		// replacement, one for the literal append and two for the alias.
		checkStorageOwnership(t, "owned_triple_join_append_console.dr", 22, []string{
			`return__dream_string_append_owned(&third,@entry@nested());`,
			`dr_console_writeln(__dream_string_append_owned(&changed,@entry@extended(__dream_string_assign(&changed,"new"),(count++))));`,
			`dr_console_write(__dream_string_append_owned(&text,@entry@extended("third-",(count++))));`,
			`dr_console_writeln(__dream_string_append(&alias,@entry@borrowed(alias)));`,
		}, "newnewouter-inner-B\nnewnewouter-inner-B!\nA+third-outer-inner-BA+third-outer-inner-B\n2\nsamesame\nsamesame\n", true)
	})

	t.Run("fourth_join_console_append", func(t *testing.T) {
		// Eleven releases per append with cleanup, two argument replacements,
		// one later literal append, and two releases for the borrowed self-append.
		checkStorageOwnershipWithModule(t, "owned_fourth_join_append_console.dr", 27, []string{
			`return__dream_string_append_owned(&last,@module@extended());`,
			`dr_console_write(__dream_string_append_owned(&text,@module@fourth(__dream_string_assign(&text,"left"),(count++))));`,
			`dr_console_writeln(__dream_string_append_owned(&changed,@module@fourth(__dream_string_assign(&changed,"right"),(count++))));`,
			`dr_console_writeln(__dream_string_append(&alias,@module@borrowed(alias)));`,
			`dr_console_writeln(__dream_string_append(&changed,@module@fifth()));`,
		}, "leftleftthird-outer-inner-Bleftleftthird-outer-inner-B!\n1\nrightrightthird-outer-inner-B\nrightrightthird-outer-inner-B\n2\nsamesame\nsamesame\n", 0, withFourthJoinImports)
	})

	t.Run("nested_join_wrapper_append", func(t *testing.T) {
		// Each proven wrapper adds seven releases. Replacement of changed and
		// the borrowed self-append add one apiece. The extra-statement wrapper
		// adds six and leaves its factory operand live until shutdown.
		checkStorageOwnershipWithLiveCount(t, "owned_nested_join_append_wrapper.dr", 22, []string{
			`return__dream_string_append_owned(&inner,@entry@owned());`,
			`return__dream_string_append_owned(&outer,@entry@joined());`,
			`@entry@view(__dream_string_append_owned(&changed,@entry@nested(__dream_string_assign(&changed,"new"),(count++))));`,
			`@entry@showText(__dream_string_append_owned(&text,@entry@nested("outer-",(count++))));`,
			`@entry@view(__dream_string_append(&text,@entry@borrowed(text)));`,
			`@entry@viewExtra(__dream_string_append(&fallback,@entry@nested("outer-",0)));`,
		}, "newnewinner-B\nnewnewinner-B\nA+outer-inner-BA+outer-inner-B\n2\nA+outer-inner-BA+outer-inner-B\nA+outer-inner-BA+outer-inner-B\nstill-outer-inner-B\nextra\nstill-outer-inner-B\n", 1)
	})

	t.Run("triple_join_wrapper_append", func(t *testing.T) {
		// Each owned append accounts for nine releases. The replacement,
		// literal append, and borrowed alias account for four more.
		checkStorageOwnership(t, "owned_triple_join_append_wrapper.dr", 22, []string{
			`return__dream_string_append_owned(&third,@entry@nested());`,
			`@entry@view(__dream_string_append_owned(&changed,@entry@extended(__dream_string_assign(&changed,"new"),(count++))));`,
			`@entry@showText(__dream_string_append_owned(&text,@entry@extended("third-",(count++))));`,
			`@entry@view(__dream_string_append(&alias,@entry@borrowed(alias)));`,
		}, "newnewouter-inner-B\nnewnewouter-inner-B!\nA+third-outer-inner-BA+third-outer-inner-B\n2\nsamesame\nsamesame\n", true)
	})

	t.Run("fourth_join_wrapper_append", func(t *testing.T) {
		// Eleven releases per proven append, plus two argument replacements,
		// one literal append, and two releases for the borrowed self-append.
		// The extra-statement wrapper adds ten and leaves its operand live.
		checkStorageOwnershipWithModule(t, "owned_fourth_join_append_wrapper.dr", 37, []string{
			`return__dream_string_append_owned(&last,@module@extended());`,
			`@module@showText(__dream_string_append_owned(&text,@module@fourth(__dream_string_assign(&text,"left"),(count++))));`,
			`@module@view(__dream_string_append_owned(&changed,@module@fourth(__dream_string_assign(&changed,"right"),(count++))));`,
			`@module@view(__dream_string_append(&alias,@module@borrowed(alias)));`,
			`@module@view(__dream_string_append(&changed,@module@fifth()));`,
			`@module@viewExtra(__dream_string_append(&fallback,@module@fourth("extra-",0)));`,
		}, "leftleftthird-outer-inner-Bleftleftthird-outer-inner-B!\n1\nrightrightthird-outer-inner-B\nrightrightthird-outer-inner-B\n2\nsamesame\nsamesame\nstill-extra-third-outer-inner-B\nextra\nstill-extra-third-outer-inner-B\n", 1, withFourthJoinImports)
	})

	tr := NewTestRunner(t)
	defer tr.Cleanup()
	for _, modules := range []bool{false, true} {
		for _, rejected := range []struct{ declaration, operand, diagnostic string }{
			{`const string text = "fixed";`, `" suffix"`, "cannot assign to const variable 'text'"},
			{`string text = "fixed";`, `1`, "string '+=' requires a string or null operand"},
			{`string text = "fixed";`, `1.5`, "string '+=' requires a string or null operand"},
			{`string text = "fixed";`, `true`, "string '+=' requires a string or null operand"},
			{`string text = "fixed";`, `'x'`, "string '+=' requires a string or null operand"},
		} {
			work := t.TempDir()
			text := rejected.declaration + "\ntext += " + rejected.operand + ";\n"
			args := []string{"--dev"}
			if modules {
				text = "import labels; " + text
				args = append(args, "--multi-file")
				if err := os.WriteFile(filepath.Join(work, "labels.dr"), []byte("module labels;"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			source := filepath.Join(work, "input.dr")
			if err := os.WriteFile(source, []byte(text), 0644); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			cmd := exec.CommandContext(ctx, tr.compilerPath, append(args, source)...)
			cmd.Dir = work
			out, err := cmd.CombinedOutput()
			cancel()
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 || ctx.Err() == context.DeadlineExceeded {
				t.Fatalf("append rejection %q (modules=%v): expected exit 1, got %v: %s", rejected.operand, modules, err, out)
			}
			plain := regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(string(out), "")
			if !strings.Contains(plain, rejected.diagnostic) || !regexp.MustCompile(`\b2:\d+:`).MatchString(plain) {
				t.Fatalf("append rejection %q (modules=%v): missing positioned diagnostic: %s", rejected.operand, modules, out)
			}
			if _, err := os.Stat(filepath.Join(work, "build")); !os.IsNotExist(err) {
				t.Fatalf("append rejection created artifacts: %v", err)
			}
		}
	}
}

func TestCompiler_ScalarReturnCleanup(t *testing.T) {
	checkStorageOwnership(t, "scalar_return_cleanup.dr", 47, []string{
		`{int__dream_return_0=((structScalarToken*)inner)->value;dr_release(inner);dr_release(empty);dr_release(absent);dr_release(text);dr_release(outer);return__dream_return_0;}`,
		`{int__dream_return_0=((structScalarToken*)outer)->value;dr_release(empty);dr_release(absent);dr_release(text);dr_release(outer);return__dream_return_0;}`,
		`{int__dream_return_0=((structScalarToken*)whileBody)->value;dr_release(whileBody);dr_release(whileOuter);return__dream_return_0;}`,
		`{int__dream_return_0=((structScalarToken*)doOuter)->value;dr_release(doBody);dr_release(doOuter);return__dream_return_0;}`,
		`{int__dream_return_0=((structScalarToken*)forBody)->value;dr_release(deep);dr_release(forBody);dr_release(header);dr_release(forOuter);return__dream_return_0;}`,
		`{int__dream_return_0=((structScalarToken*)caseOwner)->value;dr_release(caseOwner);dr_release(switchOuter);return__dream_return_0;}`,
		`{int__dream_return_0=((structScalarToken*)never)->value;dr_release(never);dr_release(zeroHeader);dr_release(zeroOuter);return__dream_return_0;}`,
		`{int__dream_return_0=((structScalarToken*)zeroOuter)->value;dr_release(zeroOuter);return__dream_return_0;}`,
		`{int__dream_return_0=(@entry@recurse((depth-1))+1);dr_release(recursive);return__dream_return_0;}`,
		`{float__dream_return_0=1.5;dr_release(staticText);return__dream_return_0;}`,
		`{int__dream_return_0=(((structScalarReader*)this)->value+=1);dr_release(methodText);dr_release(instanceOwner);return__dream_return_0;}`,
		`{char__dream_return_0=(characters[(((structScalarReader*)this)->hits++)]);dr_release(charText);return__dream_return_0;}`,
		`{int__dream_return_0=(stop?(((structScalarToken*)boolOwner)->value==1):0);dr_release(boolText);dr_release(boolOwner);return__dream_return_0;}`,
		`{int__dream_return_2=((structScalarToken*)__dream_return_0)->value;dr_release(__dream_return_0);return__dream_return_2;}`,
		`{int__dream_return_3=@entry@__dream_return_2();dr_release(callText);return__dream_return_3;}`,
		`{int__dream_return_0=((structScalarToken*)completedOuter)->value;dr_release(completedOuter);return__dream_return_0;}`,
		`return1;dr_release(pendingTry);`, `return2;dr_release(pendingCatch);`,
		`return3;dr_release(pendingFinally);`,
		`{constchar*__dream_return_0=result;return__dream_return_0;}dr_release(result);`,
		`returnsource;`, `returnletter;`, `return15;`,
	}, "2\n1\n1\n4\n5\n6\n7\n8\n9\n2\n1.500000\n11\n11\nA\nZ\n2\n1\n0\n12\n13\n14\n15\nbacking\n", true,
		`dr_release(this);`, `dr_release(parameter);`, `dr_release(pointer);`,
		`dr_release(source);`, `dr_release(values);`, `dr_release(characters);`,
		`dream_string_copy(result)`)
}

func TestCompiler_VoidReturnStrings(t *testing.T) {
	checkStorageOwnership(t, "void_return_strings.dr", 40, []string{
		`{dr_release(inner);dr_release(absent);dr_release(empty);dr_release(outer);return;}`,
		`{dr_release(whileBody);dr_release(whileOuter);return;}`,
		`{dr_release(doBody);dr_release(doOuter);return;}`,
		`{dr_release(deep);dr_release(forBody);dr_release(header);dr_release(forOuter);return;}`,
		`{dr_release(caseText);dr_release(switchOuter);return;}`,
		`{dr_release(never);dr_release(zeroHeader);dr_release(zeroOuter);return;}`,
		`{dr_release(zeroOuter);return;}`, `{dr_release(recursive);return;}`,
		`{dr_release(staticText);return;}`,
		`{dr_release(methodDeep);dr_release(instanceText);return;}`,
		`{dr_release(completedOuter);return;}`,
	},
		"fall\nbacking value\ndo\nearly\nbacking value\nbacking valuex\nnormal\nafter\nstatic\ninstance\ntry\nfinally\nbacking value\n", true,
		`dr_release(parameter);`, `dr_release(pointer);`, `dr_release(source);`,
		`dr_release(values);`, `dr_release(borrowed);`, `dr_release(alias);`,
		`dr_release(this);`,
		`dr_release(pendingTry);dr_release(pendingOuter);return;`,
		`dr_release(pendingCatch);dr_release(pendingOuter);return;`,
		`dr_release(pendingFinally);dr_release(pendingOuter);return;`)
}

func TestCompiler_VoidReturnClasses(t *testing.T) {
	checkStorageOwnership(t, "void_return_classes.dr", 40, []string{
		`{dr_release(inner);dr_release(text);dr_release(outer);return;}`,
		`{dr_release(whileBody);dr_release(whileOuter);return;}`,
		`{dr_release(doBody);dr_release(doOuter);return;}`,
		`{dr_release(deep);dr_release(forBody);dr_release(bodyText);dr_release(header);dr_release(forOuter);return;}`,
		`{dr_release(caseOwner);dr_release(switchOuter);return;}`,
		`{dr_release(switchOuter);return;}`,
		`{dr_release(never);dr_release(zeroHeader);dr_release(zeroOuter);return;}`,
		`{dr_release(zeroOuter);return;}`, `{dr_release(recursive);return;}`,
		`{dr_release(staticOwner);return;}`,
		`{dr_release(methodText);dr_release(instanceOwner);return;}`,
		`{dr_release(completedOuter);return;}`,
		`{dr_release(reader);dr_release(backing);return;}`,
	},
		"2\n1\n4\n5\n6\n7\n8\n9\n9\nbacking\n", true,
		`dr_release(this);`,
		`dr_release(pendingTry);dr_release(pendingOuter);return;`,
		`dr_release(pendingCatch);dr_release(pendingOuter);return;`,
		`dr_release(pendingFinally);dr_release(pendingOuter);return;`)
}

func TestCompiler_LoopExitClasses(t *testing.T) {
	checkStorageOwnership(t, "loop_exit_classes.dr", 33, []string{
		`{dr_release(deep);dr_release(text);dr_release(whileBody);continue;}`,
		`{dr_release(deep);dr_release(text);dr_release(whileBody);break;}`,
		`{dr_release(doBody);continue;}`, `{dr_release(doBody);break;}`,
		`{dr_release(switchContinue);dr_release(forBody);continue;}`,
		`{dr_release(switchBreak);break;}`, `{dr_release(forBody);break;}`,
		`{dr_release(innerBody);continue;}`, `{dr_release(innerBody);break;}`,
		`}dr_release(innerHeader);}`, `{dr_release(outerBody);break;}`,
		`{dr_release(loopInSwitch);break;}`, `{dr_release(caseOwner);break;}`,
		`{dr_release(staticToken);continue;}`, `{dr_release(instanceToken);break;}`,
		`{dr_release(topBody);continue;}`, `{dr_release(topBody);break;}`,
		`}dr_release(header);}`, `}dr_release(topHeader);}`,
		`dr_release(late);`, `dr_release(switchNormal);`,
		`dr_release(survivor);`, `dr_release(reader);`,
	},
		"2\n9\n3\n1\nheader\n2\nheader\n7\n8\n10\n11\n12\ntop\n", true)
}

func checkStringOwnership(t *testing.T, fixture string, releases int, emittedChecks []string, want string, forbiddenChecks ...string) {
	t.Helper()
	checkStorageOwnership(t, fixture, releases, emittedChecks, want, false, forbiddenChecks...)
}

func checkStorageOwnership(t *testing.T, fixture string, releases int, emittedChecks []string, want string, emptyBeforeShutdown bool, forbiddenChecks ...string) {
	t.Helper()
	liveCount := -1
	if emptyBeforeShutdown {
		liveCount = 0
	}
	checkStorageOwnershipWithLiveCount(t, fixture, releases, emittedChecks, want, liveCount, forbiddenChecks...)
}

func TestCompiler_ConditionalBorrowedReturn(t *testing.T) {
	// Only five selected owned allocations survive; caller-backed leaves retain
	// no extra reference. All seventy-five other allocations must be released.
	checkStorageOwnershipWithLiveCount(t, "conditional_borrowed_return.dr", 75, []string{
		`{constchar*__dream_return_0=(@entry@chooseBorrowed(left,effects,a)?(@entry@chooseBorrowed(inner,effects,b)?source:left):(@entry@chooseBorrowed("other",effects,b)?other:"literal"));dr_release(inner);dr_release(innerOwner);dr_release(empty);dr_release(absent);dr_release(right);if(left!=__dream_return_0)dr_release(left);dr_release(outerOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(a?source:right);dr_release(empty);dr_release(absent);if(right!=__dream_return_0)dr_release(right);dr_release(left);dr_release(outerOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(@entry@chooseBorrowed(header,effects,choice)?source:header);dr_release(bodyText);dr_release(bodyOwner);if(header!=__dream_return_0)dr_release(header);dr_release(outerText);return__dream_return_0;}`,
		`{constchar*__dream_return_0=((i>0)?source:"after");dr_release(outerText);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(choice?source:"static");dr_release(staticText);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(choice?source:result);dr_release(owner);if(result!=__dream_return_0)dr_release(result);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(choice?source:(0?absent:empty));dr_release(discard);if(empty!=__dream_return_0)dr_release(empty);if(absent!=__dream_return_0)dr_release(absent);return__dream_return_0;}`,
		`{constchar*__dream_return_2=(@entry@__dream_return_1(effects)?__dream_return_0:"unused");dr_release(collisionText);return__dream_return_2;}`,
		`{constchar*__dream_return_0=(1?source:"unused");dr_release(completedText);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(1?source:"unused");dr_release(otherText);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(choice?source:source);dr_release(repeatedText);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(@entry@chooseBorrowed(__dream_string_append(&owned,"x"),effects,1)?source:owned);dr_release(discard);if(owned!=__dream_return_0)dr_release(owned);return__dream_return_0;}`,
		`return(choice?source:@entry@completedMixed(source));dr_release(callText);`,
		`return(choice?source:"try-literal");dr_release(pendingTry);`,
		`return(choice?source:"catch-literal");dr_release(pendingCatch);`,
		`return(choice?source:"finally-literal");dr_release(pendingFinally);`,
		`return(((source=owned)=="x")?source:"literal");dr_release(owned);`,
		`return(1?source:(choice?other:"literal"));dr_release(owned);`,
		`return(choice?source:(source=owned));dr_release(owned);`,
		`return(choice?(dream_concat(source,"x")):owned);dr_release(owned);`,
	},
		"backing\ninner\nbacking\nbacking\ninner\nbacking\nbacking\nother\nsecond\nbacking\nother\nliteral\nbacking\nright\nheader\nbacking\nheader\nheader\nbacking\nbacking\nstatic\nbacking\nbacking\nbacking\n\nnull\n\nbacking\nbacking\nbacking\nbacking\nbacking\nchangex\nbacking\n12\nbacking\nsecond\nbacking\nchanged\n", 5,
		`dr_release(this);`, `dr_release(source);`, `dr_release(other);`,
		`dr_release(effects);`, `dr_retain(`, `dream_string_copy((`,
		`dream_string_copy(__dream_return_`)
	t.Run("borrowed_then", func(t *testing.T) {
		checkReboundParameterReturns(t, `stop ? (stop ? owned : source) : "literal"`,
			`return(stop?(stop?owned:source):"literal");`)
	})
	t.Run("borrowed_else", func(t *testing.T) {
		checkReboundParameterReturns(t, `stop ? "literal" : (stop ? source : owned)`,
			`return(stop?"literal":(stop?source:owned));`)
	})
}

func TestCompiler_BorrowedParameterReturn(t *testing.T) {
	// Caller-backed results introduce no retained allocations. Rebound parameters
	// remain emission-only controls until their alias lifetime is qualified.
	checkStorageOwnership(t, "borrowed_parameter_return.dr", 58, []string{
		`{constchar*__dream_return_0=source;dr_release(innerText);dr_release(innerOwner);dr_release(empty);dr_release(absent);dr_release(first);dr_release(outerOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=source;dr_release(empty);dr_release(absent);dr_release(first);dr_release(outerOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=source;dr_release(bodyText);dr_release(bodyOwner);dr_release(header);dr_release(outerText);return__dream_return_0;}`,
		`{constchar*__dream_return_0=source;dr_release(outerText);return__dream_return_0;}`,
		`{constchar*__dream_return_0=source;dr_release(caseOwner);dr_release(caseText);dr_release(outerSwitch);return__dream_return_0;}`,
		`{constchar*__dream_return_0=source;dr_release(staticText);return__dream_return_0;}`,
		`{constchar*__dream_return_0=source;dr_release(instanceOwner);dr_release(instanceText);return__dream_return_0;}`,
		`{constchar*__dream_return_0=source;dr_release(recursiveOwner);dr_release(recursiveText);return__dream_return_0;}`,
		`{constchar*__dream_return_0=source;dr_release(completedText);return__dream_return_0;}`,
		`{constchar*__dream_return_1=__dream_return_0;dr_release(collisionText);return__dream_return_1;}`,
		`{constchar*__dream_return_0=source;dr_release(otherText);return__dream_return_0;}`,
		`returnsource;dr_release(reboundText);`, `returnsource;dr_release(expressionText);`,
		`returnsource;dr_release(pendingTry);`, `returnsource;dr_release(pendingCatch);`,
		`returnsource;dr_release(pendingFinally);`,
		`{constchar*__dream_return_0=(choice?source:"literal");dr_release(conditionalText);return__dream_return_0;}`,
	},
		"backing\nbacking\nliteral\n\nnull\nbacking\nbacking\nbacking\nbacking\nbacking\nbacking\nbacking\nbacking\nbacking\nbacking\nbacking\nchanged\n", true,
		`dr_release(this);`, `dr_release(source);`, `dr_release(pointer);`,
		`dr_retain(`, `dream_string_copy(__dream_return_`)
	checkReboundParameterReturns(t, "source", "returnsource;")
}

func checkReboundParameterReturns(t *testing.T, result, emittedReturn string) {
	t.Helper()
	tr := NewTestRunner(t)
	defer tr.Cleanup()
	// Later writes can execute before an earlier syntactic return on another
	// iteration. Nested writes must also block the whole-body lifetime proof.
	for _, mode := range []bool{false, true} {
		for _, tc := range []struct{ name, statement string }{
			{"direct", `source = owned;`},
			{"branch", `if (stop) source = owned;`},
			{"conditional", `stop ? (source = owned) : "literal";`},
			{"initializer", `string snapshot = (source = owned);`},
			{"argument", `Console.WriteLine(source = owned);`},
			{"while_condition", `while ((source = owned) == "x") { break; }`},
			{"do_body", `do { source = owned; } while (false);`},
			{"for_init", `for (source = owned; false;) { }`},
			{"for_update", `for (int i = 0; i < 1; source = owned) { i++; }`},
			{"switch", `switch (1) { case 1: source = owned; break; }`},
			{"finally", `try { } catch { } finally { source = owned; }`},
			{"index", `string values[1]; values[(source = owned) == "x" ? 0 : 0] = "value";`},
		} {
			t.Run(fmt.Sprintf("rebound_%s/modules=%v", tc.name, mode), func(t *testing.T) {
				work := t.TempDir()
				text := `func string probe(bool stop, string source) {
string owned = "owned";
if (stop) return ` + result + `;
` + tc.statement + `
return ` + result + `;
}`
				args := []string{"--dev"}
				if mode {
					text = "import labels;\n" + text
					args = append(args, "--multi-file")
					if err := os.WriteFile(filepath.Join(work, "labels.dr"), []byte("module labels;"), 0644); err != nil {
						t.Fatal(err)
					}
				}
				source := filepath.Join(work, "input.dr")
				if err := os.WriteFile(source, []byte(text), 0644); err != nil {
					t.Fatal(err)
				}
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				cmd := exec.CommandContext(ctx, tr.compilerPath, append(args, source)...)
				cmd.Dir = tr.projectRoot
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("rebound emission failed: %v\n%s", err, out)
				}
				data, err := os.ReadFile(filepath.Join(tr.projectRoot, "build", "bin", "dream.c"))
				if err != nil {
					t.Fatal(err)
				}
				c := strings.Join(strings.Fields(string(data)), "")
				if strings.Count(c, emittedReturn) != 2 || strings.Contains(c, "__dream_return_") {
					t.Fatalf("rebound parameter must retain both original returns:\n%s", data)
				}
			})
		}
	}
}

func TestCompiler_ConditionalLocalReturn(t *testing.T) {
	// Fourteen selected nonnull allocations keep their original reference;
	// the sixty-four other allocations must be released before shutdown.
	checkStorageOwnershipWithLiveCount(t, "conditional_local_return.dr", 64, []string{
		`{constchar*__dream_return_0=(@entry@chooseLocal(left,effects,a)?(@entry@chooseLocal(inner,effects,b)?left:right):(@entry@chooseLocal("other",effects,b)?inner:"literal"));if(inner!=__dream_return_0)dr_release(inner);dr_release(innerOwner);dr_release(empty);dr_release(absent);if(right!=__dream_return_0)dr_release(right);if(left!=__dream_return_0)dr_release(left);dr_release(outerOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(a?left:"fallback");dr_release(empty);dr_release(absent);dr_release(right);if(left!=__dream_return_0)dr_release(left);dr_release(outerOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(@entry@chooseLocal(header,effects,headerResult)?header:body);if(body!=__dream_return_0)dr_release(body);dr_release(bodyOwner);if(header!=__dream_return_0)dr_release(header);dr_release(outer);return__dream_return_0;}`,
		`{constchar*__dream_return_0=((i>0)?"after":outer);if(outer!=__dream_return_0)dr_release(outer);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(choice?result:"static-literal");dr_release(discard);if(result!=__dream_return_0)dr_release(result);return__dream_return_0;}`,
		`{constchar*__dream_return_0=((((structConditionalLocalReader*)this)->value>0)?result:"never");dr_release(owner);if(result!=__dream_return_0)dr_release(result);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(choice?absent:empty);dr_release(discard);if(empty!=__dream_return_0)dr_release(empty);if(absent!=__dream_return_0)dr_release(absent);return__dream_return_0;}`,
		`{constchar*__dream_return_2=(@entry@__dream_return_1(effects)?__dream_return_0:"never");dr_release(discard);if(__dream_return_0!=__dream_return_2)dr_release(__dream_return_0);return__dream_return_2;}`,
		`{constchar*__dream_return_0=(1?result:"never");dr_release(discard);if(result!=__dream_return_0)dr_release(result);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(@entry@chooseLocal(result,effects,1)?result:result);dr_release(discard);if(result!=__dream_return_0)dr_release(result);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(@entry@chooseLocal(__dream_string_append(&result,"x"),effects,1)?result:other);if(other!=__dream_return_0)dr_release(other);if(result!=__dream_return_0)dr_release(result);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(0?left:right);if(right!=__dream_return_0)dr_release(right);if(left!=__dream_return_0)dr_release(left);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(choice?owned:source);if(owned!=__dream_return_0)dr_release(owned);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(a?(b?owned:"literal"):source);if(owned!=__dream_return_0)dr_release(owned);return__dream_return_0;}`,
		`return(choice?owned:@entry@completedLocal());dr_release(owned);`,
		`return(choice?text:"try-literal");dr_release(text);`,
		`return(choice?text:"catch-literal");dr_release(text);`,
		`return(choice?text:"finally-literal");dr_release(text);`,
	},
		"backing\ninner\nbacking\nbacking\ninner\nright\nbacking\nother\ninner\nbacking\nother\nliteral\nbacking\nfallback\nheader\nheader\nheader\nbody\nafter\nstatic\nstatic-literal\nbacking\nnull\n\ncollision\ncollision\ncompleted\nsame\nsame\nmutatex\nmutatex\nequal\n13\nbacking\nbacking\nchanged\n", 14,
		`dr_release(this);`, `dr_release(source);`, `dr_release(effects);`, `dr_retain(`,
		`dream_string_copy((`, `dream_string_copy(__dream_return_`)
}

func TestCompiler_ConditionalLiteralReturn(t *testing.T) {
	// Static leaves need no retained result; conditions must run before cleanup.
	checkStorageOwnership(t, "conditional_literal_return.dr", 55, []string{
		`{constchar*__dream_return_0=(@entry@chooseLiteral(outerText,effects,((structConditionalReturnToken*)outerOwner)->value)?(@entry@chooseLiteral(innerText,effects,((structConditionalReturnToken*)innerOwner)->value)?"":"quoted\"value\""):(@entry@chooseLiteral("right",effects,((structConditionalReturnToken*)innerOwner)->value)?"right-yes":"right-no"));dr_release(innerText);dr_release(innerOwner);dr_release(empty);dr_release(absent);dr_release(outerText);dr_release(outerOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=((root>0)?"fall-yes":"fall-no");dr_release(empty);dr_release(absent);dr_release(outerText);dr_release(outerOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(@entry@chooseLiteral(header,effects,((structConditionalReturnToken*)bodyOwner)->value)?"loop-yes":"loop-no");dr_release(bodyText);dr_release(bodyOwner);dr_release(header);dr_release(loopOuter);return__dream_return_0;}`,
		`{constchar*__dream_return_0=((i>0)?"after":"");dr_release(loopOuter);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(choice?"static-yes":"static-no");dr_release(staticText);return__dream_return_0;}`,
		`{constchar*__dream_return_0=((((structConditionalReturnReader*)this)->value>0)?"instance":"unused");dr_release(instanceText);dr_release(instanceOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(1?"completed":"unused");dr_release(completedText);return__dream_return_0;}`,
		`{constchar*__dream_return_2=(@entry@__dream_return_1(effects)?"collision":"unused");dr_release(__dream_return_0);return__dream_return_2;}`,
		`return(choice?"plain":"");`,
		`{constchar*__dream_return_0=(choice?source:"literal");dr_release(thenDiscard);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(choice?"literal":source);dr_release(elseDiscard);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(a?(b?"literal":source):"other");dr_release(nestedDiscard);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(a?"other":(b?source:"literal"));dr_release(nestedElseDiscard);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(choice?"literal":ownedLeaf);if(ownedLeaf!=__dream_return_0)dr_release(ownedLeaf);return__dream_return_0;}`,
		`return(choice?@entry@noConditionalLocals(1):"literal");dr_release(callDiscard);`,
		`return(choice?"try-a":"try-b");dr_release(pendingTry);`,
		`return(choice?"catch-a":"catch-b");dr_release(pendingCatch);`,
		`return(choice?"finally-a":"finally-b");dr_release(pendingFinally);`,
	},
		"backing\nnested\n\n2\nbacking\nnested\nquoted \"value\"\n2\nbacking\nright\nright-yes\n2\nbacking\nright\nright-no\n2\nfall-yes\nfall-no\nheader\nloop-no\n1\nafter\n1\nstatic-yes\nstatic-no\ninstance\ncompleted\ncollision\n2\nplain\n\n1\n\nbacking\n", true,
		`dr_release(this);`, `dr_release(source);`, `dr_release(effects);`,
		`dream_string_copy((`, `dr_retain(`)
}

func TestCompiler_LiteralStringReturn(t *testing.T) {
	// Static results need no retained allocation; every scoped owner is released.
	checkStorageOwnership(t, "literal_string_return.dr", 51, []string{
		`{constchar*__dream_return_0="early";dr_release(innerText);dr_release(innerOwner);dr_release(empty);dr_release(absent);dr_release(first);dr_release(outerOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0="fall";dr_release(empty);dr_release(absent);dr_release(first);dr_release(outerOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0="loop";dr_release(bodyOwner);dr_release(bodyText);dr_release(header);dr_release(forOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0="after";dr_release(forOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0="case";dr_release(caseOwner);dr_release(caseText);dr_release(switchText);return__dream_return_0;}`,
		`{constchar*__dream_return_0="";dr_release(switchText);return__dream_return_0;}`,
		`{constchar*__dream_return_0="while";dr_release(whileText);dr_release(whileOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0="do";dr_release(doOwner);dr_release(doText);return__dream_return_0;}`,
		`{constchar*__dream_return_0="static";dr_release(staticText);return__dream_return_0;}`,
		`{constchar*__dream_return_0="instance";dr_release(instanceText);dr_release(instanceOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0="recursive";dr_release(recursiveOwner);dr_release(recursiveText);return__dream_return_0;}`,
		`{constchar*__dream_return_0="completed";dr_release(completedText);return__dream_return_0;}`,
		`{constchar*__dream_return_0="never";dr_release(neverText);dr_release(zeroHeader);dr_release(zeroText);return__dream_return_0;}`,
		`{constchar*__dream_return_0="zero";dr_release(zeroText);return__dream_return_0;}`,
		`{constchar*__dream_return_2="collision";dr_release(__dream_return_0);return__dream_return_2;}`,
		`{constchar*__dream_return_0="quoted\"value\"";dr_release(escapedText);return__dream_return_0;}`,
		`return"plain";`, `return"try";dr_release(pendingTry);`,
		`return"catch";dr_release(pendingCatch);`, `return"finally";dr_release(pendingFinally);`,
		`{constchar*__dream_return_0=source;dr_release(borrowedDiscard);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(choice?"left":"right");dr_release(compoundDiscard);return__dream_return_0;}`,
	},
		"early\nfall\nloop\nafter\ncase\n\nwhile\ndo\nstatic\ninstance\nrecursive\ncompleted\nzero\ncollision\nquoted \"value\"\nplain\nreader\nbacking\nearly\n", true,
		`dr_release(this);`, `dr_release(source);`, `dr_release(pointer);`,
		`dr_release(values);`, `dream_string_copy("early")`)
}

func TestCompiler_LocalStringReturn(t *testing.T) {
	// Seventeen nonnull returned allocations retain their existing lifetime;
	// all other scoped allocations must be released (20 classes + 25 strings).
	checkStorageOwnershipWithLiveCount(t, "local_string_return.dr", 45, []string{
		`{constchar*__dream_return_0=selected;dr_release(innerOwner);dr_release(empty);dr_release(absent);dr_release(first);dr_release(outerOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=first;dr_release(empty);dr_release(absent);dr_release(outerOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=loopText;dr_release(bodyOwner);dr_release(header);dr_release(fallback);dr_release(loopOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=fallback;dr_release(loopOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=caseText;dr_release(caseOwner);dr_release(switchText);return__dream_return_0;}`,
		`{constchar*__dream_return_0=switchText;return__dream_return_0;}`,
		`{constchar*__dream_return_0=nullText;dr_release(disposable);dr_release(nullOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=emptyText;dr_release(emptyOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=appended;dr_release(other);return__dream_return_0;}`,
		`{constchar*__dream_return_0=staticResult;dr_release(staticDiscard);return__dream_return_0;}`,
		`{constchar*__dream_return_0=instanceResult;dr_release(instanceOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=deeper;dr_release(recursiveOwner);dr_release(recursiveText);return__dream_return_0;}`,
		`{constchar*__dream_return_0=recursiveText;dr_release(recursiveOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_2=__dream_return_0;dr_release(collisionDiscard);return__dream_return_2;}`,
		`{constchar*__dream_return_0=completedText;dr_release(completedOwner);return__dream_return_0;}`,
		`{constchar*__dream_return_0=neverText;dr_release(zeroHeader);dr_release(zeroText);return__dream_return_0;}`,
		`{constchar*__dream_return_0=whileText;dr_release(whileOwner);dr_release(whileOuter);return__dream_return_0;}`,
		`{constchar*__dream_return_0=doText;dr_release(doOuter);return__dream_return_0;}`,
		`returnpendingTry;dr_release(pendingTry);`,
		`returnpendingCatch;dr_release(pendingCatch);`,
		`returnpendingFinally;dr_release(pendingFinally);`,
		`{constchar*__dream_return_0=source;dr_release(borrowedDiscard);return__dream_return_0;}`,
		`{constchar*__dream_return_0="literal";dr_release(literalDiscard);return__dream_return_0;}`,
		`{constchar*__dream_return_0=(choice?left:right);if(right!=__dream_return_0)dr_release(right);if(left!=__dream_return_0)dr_release(left);return__dream_return_0;}`,
	},
		"backing value\nbacking value\nloop\nfallback\ncase\nswitch\nnull\nempty\nbacking value suffix\nstatic\nbacking value\nbacking value\nbacking value\ncompleted\nzero\nwhile\ndo\nreader\nbacking value\nbacking value\nchanged\n", 17,
		`dr_release(this);`, `dr_release(source);`, `dr_release(pointer);`,
		`dr_release(values);`, `dream_string_copy(selected)`,
		`dream_string_copy(__dream_return_0)`)
}

func checkStorageOwnershipWithLiveCount(t *testing.T, fixture string, releases int, emittedChecks []string, want string, liveCount int, forbiddenChecks ...string) {
	t.Helper()
	checkStorageOwnershipWithModule(t, fixture, releases, emittedChecks, want, liveCount, nil, forbiddenChecks...)
}

func checkStorageOwnershipWithModule(t *testing.T, fixture string, releases int, emittedChecks []string, want string, liveCount int, withImports func(string) (string, string), forbiddenChecks ...string) {
	t.Helper()
	tr := NewTestRunner(t)
	defer tr.Cleanup()
	program, err := os.ReadFile(filepath.Join(tr.projectRoot, "tests", "basics", "memory", fixture))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"ordinary", "module_entry"} {
		t.Run(mode, func(t *testing.T) {
			work := t.TempDir()
			text := string(program)
			options := []string{}
			if mode == "module_entry" {
				module := "module labels; export func string literal() { return \"literal\"; }"
				if withImports != nil {
					text, module = withImports(text)
				} else {
					if fixture == "indexed_string_copy.dr" {
						text = strings.ReplaceAll(text, "\"literal\";", "labels.literal();")
					} else {
						text += "\nlabels.literal();\n"
					}
					text = "import labels;\n" + text
				}
				options = append(options, "--multi-file")
				if err := os.WriteFile(filepath.Join(work, "labels.dr"), []byte(module), 0644); err != nil {
					t.Fatal(err)
				}
			}
			source := filepath.Join(work, "input.dr")
			if err := os.WriteFile(source, []byte(text), 0644); err != nil {
				t.Fatal(err)
			}
			command := func(binary string, args ...string) []byte {
				t.Helper()
				ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
				defer cancel()
				cmd := exec.CommandContext(ctx, binary, args...)
				cmd.Dir = tr.projectRoot
				cmd.Env = append(os.Environ(), "CC=zig cc")
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("%s %v failed: %v\n%s", binary, args, err, out)
				}
				return out
			}
			command(tr.compilerPath, append(options, "--dev", source)...)
			data, err := os.ReadFile(filepath.Join(tr.projectRoot, "build", "bin", "dream.c"))
			if err != nil {
				t.Fatal(err)
			}
			c := strings.Join(strings.Fields(string(data)), "")
			// Entry and imported functions get distinct prefixes in module mode.
			entry, module := "", ""
			if mode == "module_entry" {
				entry, module = "__dream_module_0_", "__dream_module_1_"
			}
			symbols := strings.NewReplacer("@entry@", entry, "@module@", module)
			for _, emitted := range emittedChecks {
				emitted = symbols.Replace(emitted)
				if !strings.Contains(c, emitted) {
					t.Fatalf("missing ownership emission %q", emitted)
				}
			}
			for _, forbidden := range forbiddenChecks {
				if strings.Contains(c, forbidden) {
					t.Fatalf("unexpected ownership emission %q", forbidden)
				}
			}
			// Preserve the generated program while allowing the harness to use the
			// real allocator with checked cleanup operands, rather than guessing
			// lifetime correctness from output that freed memory may still contain.
			generated := filepath.Join(work, "program.c")
			checked := strings.ReplaceAll(string(data), "../libs/", "")
			// The harness already includes the source allocator and custom headers;
			// installed copies use pragma once and must not redeclare DrRef.
			checked = strings.ReplaceAll(checked, "#include \"memory.h\"", "")
			checked = strings.ReplaceAll(checked, "#include \"custom.h\"", "")
			if err := os.WriteFile(generated, []byte(checked), 0644); err != nil {
				t.Fatal(err)
			}
			binary := filepath.Join(work, "checked-strings")
			if runtime.GOOS == "windows" {
				binary += ".exe"
			}
			// Match build.zig's runtime feature macros, including the POSIX strdup
			// declaration used by exception.c when compiling with Linux C11 headers.
			compileArgs := []string{"cc", "-std=c11", "-D_GNU_SOURCE", "-fsanitize=undefined",
				fmt.Sprintf("-DDREAM_STRING_RELEASES=%d", releases),
				"-DDREAM_STRING_PROGRAM=\"" + filepath.ToSlash(generated) + "\"",
				"-I" + filepath.Join(tr.projectRoot, "src", "runtime", "memory"),
				"-I" + filepath.Join(tr.projectRoot, "build", "libs"),
				filepath.Join(tr.projectRoot, "codex", "c", "indexed_string_harness.c"),
				filepath.Join(tr.projectRoot, "src", "runtime", "extensions", "custom.c"),
				filepath.Join(tr.projectRoot, "src", "runtime", "io", "console.c"),
				filepath.Join(tr.projectRoot, "src", "runtime", "exceptions", "exception.c")}
			if liveCount == 0 {
				compileArgs = append(compileArgs, "-DDREAM_EMPTY_BEFORE_SHUTDOWN")
			} else if liveCount > 0 {
				compileArgs = append(compileArgs, fmt.Sprintf("-DDREAM_LIVE_BEFORE_SHUTDOWN=%d", liveCount))
			}
			if runtime.GOOS == "windows" {
				// Exercise Linux's headers and linker here as well: a native Windows
				// build alone does not detect missing POSIX feature-test macros.
				linuxArgs := append([]string{}, compileArgs...)
				linuxArgs = append(linuxArgs, "-target", "x86_64-linux-gnu", "-o", filepath.Join(work, "checked-strings-linux"))
				command("zig", linuxArgs...)
			}
			command("zig", append(compileArgs, "-o", binary)...)
			if got := strings.ReplaceAll(string(command(binary)), "\r\n", "\n"); got != want {
				t.Fatalf("checked runtime: got %q, want %q", got, want)
			}
			command(tr.compilerPath, append(options, source)...)
			executable := "dream"
			if runtime.GOOS == "windows" {
				executable += ".exe"
			}
			if got := strings.ReplaceAll(string(command(filepath.Join(tr.projectRoot, executable))), "\r\n", "\n"); got != want {
				t.Fatalf("linked runtime: got %q, want %q", got, want)
			}
		})
	}
}
