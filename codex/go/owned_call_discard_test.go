package dream_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestCompiler_OwnedCallDiscard(t *testing.T) {
	tr := NewTestRunner(t)
	defer tr.Cleanup()
	for _, modules := range []bool{false, true} {
		t.Run(fmt.Sprintf("lifetime/modules=%v", modules), func(t *testing.T) {
			work := t.TempDir()
			data, err := os.ReadFile(filepath.Join(tr.projectRoot, "tests/basics/memory/owned_call_discard.dr"))
			if err != nil {
				t.Fatal(err)
			}
			source := filepath.Join(work, "input.dr")
			program := string(data)
			var options []string
			entry, identity := "", "factory"
			joined, nested, deeper, fourth := "joined", "nested", "deeper", "fourth"
			borrowedJoin, joinedTwice, joinedThrice := "borrowedJoin", "joinedTwice", "joinedThrice"
			joinedFourTimes := "joinedFourTimes"
			entryDiscards := 10
			if modules {
				entry, identity = "__dream_module_0_", "__dream_module_1_factory"
				joined = "__dream_module_1_joined"
				nested = "__dream_module_1_nested"
				deeper = "__dream_module_1_deeper"
				fourth = "__dream_module_1_fourth"
				borrowedJoin = "__dream_module_1_borrowedJoin"
				joinedTwice = "__dream_module_1_joinedTwice"
				joinedThrice = "__dream_module_1_joinedThrice"
				joinedFourTimes = "__dream_module_1_joinedFourTimes"
				entryDiscards-- // The identity probe calls the imported definition.
				options = append(options, "--multi-file")
				program = "import labels;\n" + strings.Replace(program, "{ factory(); }", "{ labels.factory(); }", 1)
				program = strings.Replace(program, "(joined(count++))", "(labels.joined(count++))", 1)
				program = strings.Replace(program, "(nested(count++))", "(labels.nested(count++))", 1)
				program = strings.Replace(program, "(deeper(count++))", "(labels.deeper(count++))", 1)
				program = strings.Replace(program, "(fourth(count++))", "(labels.fourth(count++))", 1)
				program = strings.ReplaceAll(program, "(borrowedJoin(", "(labels.borrowedJoin(")
				program = strings.Replace(program, "(joinedTwice(backing, count++))", "(labels.joinedTwice(backing, count++))", 1)
				program = strings.Replace(program, "(joinedThrice(backing, count++))", "(labels.joinedThrice(backing, count++))", 1)
				program = strings.Replace(program, "(joinedFourTimes(backing, count++))", "(labels.joinedFourTimes(backing, count++))", 1)
				program += "\nlabels.empty();\n"
				if err := os.WriteFile(filepath.Join(work, "labels.dr"), []byte(`module labels;
export func string factory() { string result = "owned"; return result; }
export func string joined(int value) { string result = "start"; return (result += factory()); }
export func string nested(int value) { string result = "outer-"; return (result += joined(value)); }
export func string deeper(int value) { string result = "third-"; return (result += nested(value)); }
export func string fourth(int value) { string result = "fourth-"; return (result += deeper(value)); }
func string borrow(string source) { return source; }
export func string borrowedJoin(string source, int value) {
    string result = "left-";
    return (result += borrow(source));
}
export func string joinedTwice(string source, int value) {
    string result = "outer-";
    return (result += borrowedJoin(source, value));
}
export func string joinedThrice(string source, int value) {
    string result = "third-";
    return (result += joinedTwice(source, value));
}
export func string joinedFourTimes(string source, int value) {
    string result = "fourth-";
    return (result += joinedThrice(source, value));
}
export func string empty() { return ""; }`), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(source, []byte(program), 0644); err != nil {
				t.Fatal(err)
			}
			command := func(binary string, args ...string) string {
				t.Helper()
				ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
				defer cancel()
				cmd := exec.CommandContext(ctx, binary, args...)
				cmd.Dir, cmd.Env = tr.projectRoot, append(os.Environ(), "CC=zig cc")
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("%s %v: %v\n%s", binary, args, err, out)
				}
				return strings.ReplaceAll(string(out), "\r\n", "\n")
			}
			command(tr.compilerPath, append(append([]string{}, options...), "--dev", source)...)
			data, err = os.ReadFile(filepath.Join(tr.projectRoot, "build/bin/dream.c"))
			if err != nil {
				t.Fatal(err)
			}
			c := strings.Join(strings.Fields(string(data)), "")
			for _, call := range []string{
				entry + "clone(backing)",
				entry + `clone(__dream_string_assign(&backing,"changed"))`,
				entry + "clone(missing)", entry + "empty()", entry + "escaped()",
				entry + "absent()", entry + "effect((count++))",
			} {
				want := "dr_release((void*)" + call + ");"
				if !strings.Contains(c, want) {
					t.Errorf("missing exact discard release %q", want)
				}
			}
			if got := strings.Count(c, "dr_release((void*)"+entry+"factory());"); got != entryDiscards {
				t.Errorf("entry factory release sites: %d, want %d", got, entryDiscards)
			}
			if modules && strings.Count(c, "dr_release((void*)"+identity+"());") != 1 {
				t.Error("expected one release of the imported factory result")
			}
			if strings.Contains(c, "dr_retain(") ||
				strings.Contains(c, "dr_release((void*)"+entry+"borrow(") ||
				strings.Contains(c, "dr_release((void*)"+entry+"literal(") ||
				(modules && (!strings.Contains(c, "__dream_module_1_empty();") ||
					strings.Contains(c, "dr_release((void*)__dream_module_1_empty("))) {
				t.Error("discard must preserve borrowed results and add no retain")
			}
			if t.Failed() {
				return
			}
			for _, arg := range []string{"backing", "missing"} {
				call := borrowedJoin + "(" + arg + ",(count++))"
				if strings.Count(c, call) != 1 || strings.Count(c, "dr_release((void*)"+call+");") != 1 {
					t.Errorf("expected one call and direct release of %q", call)
				}
			}
			for _, name := range []string{joinedTwice, joinedThrice, joinedFourTimes} {
				call := name + "(backing,(count++))"
				if strings.Count(c, call) != 1 || strings.Count(c, "dr_release((void*)"+call+");") != 1 {
					t.Errorf("expected one call and direct release of %q", call)
				}
			}

			generated := filepath.Join(work, "program.c")
			checked := strings.NewReplacer("../libs/", "", `#include "memory.h"`, "", `#include "custom.h"`, "").Replace(string(data))
			if err := os.WriteFile(generated, []byte(checked), 0644); err != nil {
				t.Fatal(err)
			}
			args := []string{"cc", "-std=c11", "-D_GNU_SOURCE", "-fsanitize=undefined",
				"-DDREAM_IDENTITY_PROBE=" + entry + "identityProbe",
				"-DDREAM_JOIN_DISCARD_PROBE=" + entry + "joinDiscardProbe",
				"-DDREAM_NESTED_JOIN_DISCARD_PROBE=" + entry + "nestedJoinDiscardProbe",
				"-DDREAM_TRIPLE_JOIN_DISCARD_PROBE=" + entry + "tripleJoinDiscardProbe",
				"-DDREAM_FOURTH_JOIN_DISCARD_PROBE=" + entry + "fourthJoinDiscardProbe",
				"-DDREAM_BORROWED_JOIN_DISCARD_PROBE=" + entry + "borrowedJoinDiscardProbe",
				"-DDREAM_SECOND_BORROWED_JOIN_DISCARD_PROBE=" + entry + "secondBorrowedJoinDiscardProbe",
				"-DDREAM_THIRD_BORROWED_JOIN_DISCARD_PROBE=" + entry + "thirdBorrowedJoinDiscardProbe",
				"-DDREAM_FOURTH_BORROWED_JOIN_DISCARD_PROBE=" + entry + "fourthBorrowedJoinDiscardProbe",
				"-DDREAM_STRING_PROGRAM=\"" + filepath.ToSlash(generated) + "\"",
				"-I" + filepath.Join(tr.projectRoot, "src/runtime/memory"),
				"-I" + filepath.Join(tr.projectRoot, "build/libs"),
				filepath.Join(tr.projectRoot, "codex/c/owned_call_discard_harness.c"),
				filepath.Join(tr.projectRoot, "src/runtime/extensions/custom.c"),
				filepath.Join(tr.projectRoot, "src/runtime/io/console.c"),
				filepath.Join(tr.projectRoot, "src/runtime/exceptions/exception.c")}
			suffix := ""
			if runtime.GOOS == "windows" {
				suffix = ".exe"
				command("zig", append(append([]string{}, args...), "-target", "x86_64-linux-gnu", "-o", filepath.Join(work, "checked-linux"))...)
			}
			binary := filepath.Join(work, "checked"+suffix)
			command("zig", append(args, "-o", binary)...)
			const want = "backing\nchanged\n1\n1\n1\n1\n1\n2\nbacking\n1\n1\n1\n1\n1\n1\n"
			if got := command(binary); got != want {
				t.Fatalf("checked output: %q, want %q", got, want)
			}
			for _, name := range []string{joined, nested, deeper, fourth} {
				call := name + "((count++))"
				if strings.Count(c, call) != 1 || strings.Count(c, "dr_release((void*)"+call+");") != 1 {
					t.Errorf("expected one call and direct release of %q", call)
				}
			}
			command(tr.compilerPath, append(options, source)...)
			if got := command(filepath.Join(tr.projectRoot, "dream"+suffix)); got != want {
				t.Fatalf("linked output: %q, want %q", got, want)
			}
		})
		t.Run(fmt.Sprintf("contexts/modules=%v", modules), func(t *testing.T) {
			entry := ""
			if modules {
				entry = "__dream_module_0_"
			}
			c := memberReturnEmission(t, tr, `func string factory() { string result = "owned"; return result; }
func string clone(string source) { string result = source; return result; }
func string joined() { string result = "start"; return (result += factory()); }
func string nested() { string result = "outer-"; return (result += joined()); }
func string deeper() { string result = "third-"; return (result += nested()); }
func string fourth() { string result = "fourth-"; return (result += deeper()); }
func string fifth() { string result = "fifth-"; return (result += fourth()); }
func string unproven(string source) { string result = "start"; return (result += source); }
func string borrow(string source) { return source; }
func string borrowedJoin(string source) { string result = "start"; return (result += borrow(source)); }
func string nestedBorrowedJoin(string source) { string result = "outer"; return (result += borrowedJoin(source)); }
func string thirdBorrowedJoin(string source) { string result = "third"; return (result += nestedBorrowedJoin(source)); }
func string fourthBorrowedJoin(string source) { string result = "fourth"; return (result += thirdBorrowedJoin(source)); }
func string fifthBorrowedJoin(string source) { string result = "fifth"; return (result += fourthBorrowedJoin(source)); }
async func string later() { string result = "async"; return result; }
func void run(string backing) {
    for (factory(); false; factory()) { }
    true ? factory() : "borrowed";
    clone(factory());
    for (joined(); false; joined()) { }
    true ? joined() : "borrowed";
    clone(joined());
    for (nested(); false; nested()) { }
    true ? nested() : "borrowed";
    clone(nested());
    for (deeper(); false; deeper()) { }
    true ? deeper() : "borrowed";
    clone(deeper());
    for (fourth(); false; fourth()) { }
    true ? fourth() : "borrowed";
    clone(fourth());
    fifth();
    unproven("borrowed");
    for (borrowedJoin(backing); false; borrowedJoin(backing)) { }
    true ? borrowedJoin(backing) : "borrowed";
    clone(borrowedJoin(backing));
    Console.WriteLine(borrowedJoin(backing));
    for (nestedBorrowedJoin(backing); false; nestedBorrowedJoin(backing)) { }
    true ? nestedBorrowedJoin(backing) : "borrowed";
    clone(nestedBorrowedJoin(backing));
    Console.WriteLine(nestedBorrowedJoin(backing));
    for (thirdBorrowedJoin(backing); false; thirdBorrowedJoin(backing)) { }
    true ? thirdBorrowedJoin(backing) : "borrowed";
    clone(thirdBorrowedJoin(backing));
    thirdBorrowedJoin(backing);
    for (fourthBorrowedJoin(backing); false; fourthBorrowedJoin(backing)) { }
    true ? fourthBorrowedJoin(backing) : "borrowed";
    clone(fourthBorrowedJoin(backing));
    fourthBorrowedJoin(backing);
    fifthBorrowedJoin(backing);
    later();
}`, modules)
			factory := entry + "factory()"
			joined := entry + "joined()"
			nested := entry + "nested()"
			deeper := entry + "deeper()"
			fourth := entry + "fourth()"
			borrowed := entry + "borrowedJoin(backing)"
			second := entry + "nestedBorrowedJoin(backing)"
			third := entry + "thirdBorrowedJoin(backing)"
			fourthBorrowed := entry + "fourthBorrowedJoin(backing)"
			for _, want := range []string{
				"for(" + factory + ";0;" + factory + ")",
				"(1?" + factory + ":\"borrowed\");",
				"dr_release((void*)" + entry + "clone(" + factory + "));",
				"for(" + joined + ";0;" + joined + ")",
				"(1?" + joined + ":\"borrowed\");",
				"dr_release((void*)" + entry + "clone(" + joined + "));",
				"for(" + nested + ";0;" + nested + ")",
				"(1?" + nested + ":\"borrowed\");",
				"dr_release((void*)" + entry + "clone(" + nested + "));",
				"for(" + deeper + ";0;" + deeper + ")",
				"(1?" + deeper + ":\"borrowed\");",
				"dr_release((void*)" + entry + "clone(" + deeper + "));",
				"for(" + fourth + ";0;" + fourth + ")",
				"(1?" + fourth + ":\"borrowed\");",
				"dr_release((void*)" + entry + "clone(" + fourth + "));",
				entry + "fifth();",
				entry + "unproven(\"borrowed\");",
				"for(" + borrowed + ";0;" + borrowed + ")",
				"(1?" + borrowed + ":\"borrowed\");",
				"dr_release((void*)" + entry + "clone(" + borrowed + "));",
				ownedArgumentBlock(borrowed, "dr_console_writeln", "dreamOwnedArgument0"),
				"for(" + second + ";0;" + second + ")",
				"(1?" + second + ":\"borrowed\");",
				"dr_release((void*)" + entry + "clone(" + second + "));",
				ownedArgumentBlock(second, "dr_console_writeln", "dreamOwnedArgument0"),
				"for(" + third + ";0;" + third + ")",
				"(1?" + third + ":\"borrowed\");",
				"dr_release((void*)" + entry + "clone(" + third + "));",
				"for(" + fourthBorrowed + ";0;" + fourthBorrowed + ")",
				"(1?" + fourthBorrowed + ":\"borrowed\");",
				"dr_release((void*)" + entry + "clone(" + fourthBorrowed + "));",
				entry + "fifthBorrowedJoin(backing);",
				entry + "later();",
			} {
				if !strings.Contains(c, want) {
					t.Errorf("missing context %q", want)
				}
			}
			if strings.Contains(c, "dr_release((void*)"+factory) ||
				strings.Contains(c, "dr_release((void*)"+joined) ||
				strings.Contains(c, "dr_release((void*)"+nested) ||
				strings.Contains(c, "dr_release((void*)"+entry+"deeper(") ||
				strings.Contains(c, "dr_release((void*)"+entry+"fourth(") ||
				strings.Contains(c, "dr_release((void*)"+entry+"fifth(") ||
				strings.Contains(c, "dr_release((void*)"+entry+"unproven(") ||
				strings.Contains(c, "dr_release((void*)"+entry+"borrowedJoin(") ||
				strings.Contains(c, "dr_release((void*)"+entry+"nestedBorrowedJoin(") ||
				strings.Contains(c, "dr_release((void*)"+entry+"fifthBorrowedJoin(") ||
				strings.Contains(c, "dr_release((void*)"+entry+"later(") {
				t.Error("discard release must exclude inner calls, headers, compound expressions, deeper joins and async results")
			}
			for _, call := range []string{third, fourthBorrowed} {
				if got := strings.Count(c, "dr_release((void*)"+call+");"); got != 1 {
					t.Errorf("standalone releases of %s: %d, want 1", call, got)
				}
			}
		})
	}
}
