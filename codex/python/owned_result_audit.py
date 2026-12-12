"""Check ownership of factory results across caller consumption paths.

Run from the checkout with an already built compiler, with no competing writer:
    python codex/python/owned_result_audit.py

P0049's original retention measurements remain in its pass/contract. P0050
supersedes owned_initializers: callers adopt the five originals. P0052 adds an
isolated assignment probe and reduces other_consumers survivors from five to four.
P0054 adds isolated discard and reduces other_consumers survivors to three.
P0055 isolates synchronous argument consumption and checks two exclusion cases.
P0056 releases eligible wrapper arguments and leaves two other_consumers survivors.
P0057 isolates and releases eligible direct Console arguments, leaving append as
the remaining other_consumers survivor.
P0058 releases eligible append operands and leaves the aggregate with zero survivors.
P0059 isolates an append that initializes an independent string snapshot.
P0060 isolates an append that passes its joined value directly to Console output.
P0061 isolates an append that passes its joined value to a Console wrapper.
P0063 isolates an append that returns its joined value to the caller.
P0064 adopts the proven returned join in a complete scalar string initializer.
P0065 adopts the proven returned join in a complete scalar string assignment.
P0066 releases the proven returned join after a standalone call.
P0067 releases the proven returned join after direct Console output.
P0068 releases the proven returned join after a Console wrapper returns.
P0069 releases the proven returned join after a complete append statement.
P0070 releases the proven returned join in an append that initializes a snapshot.
P0071 releases the proven returned join in an append printed directly by Console.
P0072 releases the proven returned join in an append passed to a Console wrapper.
P0073 releases the proven returned join in a directly returned append.
P0074 adopts the final allocation from two direct appends in a scalar initializer.
P0075 adopts the final allocation from two returned appends in a scalar assignment.
P0076 releases the final allocation from two returned appends after a standalone call.
P0077 releases the final allocation from two returned appends after direct Console output.
P0078 releases the final allocation from two returned appends after a Console wrapper returns.
P0079 releases the final allocation from two returned appends after a complete append statement.
P0080 releases the final allocation from two returned appends in an append initializer.
P0081 releases the final allocation from two returned appends in an append printed directly by either Console writer.
P0082 releases the final allocation from two returned appends in an append passed to either proven Console wrapper.
P0083 releases the final allocation from two returned appends in a directly returned append.
P0084 adopts the final allocation from three returned appends in a direct scalar initializer.
P0085 adopts the final allocation from three returned appends in a complete scalar assignment.
P0086 releases the final allocation from three returned appends after a standalone call.
P0087 releases the final allocation from three returned appends after either direct Console writer.
P0088 releases the same allocation after either proven Console wrapper returns.
P0089 releases the final allocation from three returned appends after a complete append statement.
P0090 releases the final allocation from three returned appends in an append initializer.
P0092 releases the same allocation in an append printed directly by either Console writer.
P0093 releases the same allocation before either proven Console wrapper receives an append.
P0094 releases the same allocation in a directly returned append.
P0095 adopts the final allocation from four returned appends in a direct scalar initializer.
P0096 adopts the final allocation from four returned appends in a complete scalar assignment.
P0097 releases the final allocation from four returned appends after a standalone call.
P0098 releases the final allocation from four returned appends after either direct Console writer.
P0099 releases the final allocation from four returned appends after either proven Console wrapper.
P0100 releases the final allocation from four returned appends after a complete append statement.
P0101 releases the same allocation in an append that initializes a snapshot.
P0102 releases the same allocation in an append printed directly by either Console writer.
P0103 releases the same allocation before either proven Console wrapper receives an append.
P0104 releases the same allocation in a directly returned append.
P0105 releases a second owned local read by the returned append's factory.
P0106 releases the owned backing of a borrowed operand after the returned append.
P0107 releases the directly named owned operand after the returned append.
P0108 releases a separate owned local when the returned append uses a borrowed parameter.
P0109 releases a separate owned local when the returned append uses a string literal.
P0110 releases a separate owned local when every result branch of the append operand is a literal.
P0111 extends conditional append cleanup to branches that select owned locals.
P0112 allows branches to select unchanged borrowed parameters and keeps caller backing live.
P0113 releases an owned local borrowed by an identity-call branch after concatenation.
P0114 releases other owned locals when an identity-call branch borrows caller storage.
P0115 applies the same cleanup to direct identity calls that borrow caller storage.
P0116 adopts a returned identity-call append in a direct scalar initializer.
P0117 adopts the same join in a complete assignment to an owned scalar string.
P0118 releases the same join immediately after a standalone call.
P0119 releases the same join after either direct Console writer returns.
P0120 releases the same join after either proven Console wrapper returns.
P0121 releases the same join after a complete append statement consumes it.
P0122 releases the same join when the append initializes a scalar snapshot.
P0123 releases the same join when either direct Console writer prints the append.
P0124 releases the same join before either proven Console wrapper receives the append.
P0125 releases the same join in a directly returned append.
P0126 adopts the second join in a direct scalar initializer after the first is released.
P0127 adopts the same second join in a complete assignment to an owned scalar.
P0128 releases the same second join immediately after a standalone call.
P0129 releases the same second join after either direct Console writer returns.
P0130 releases the same second join after either proven Console wrapper returns.
P0131 releases the same second join after a complete scalar append consumes it.
P0132 releases the same second join when the append initializes a scalar snapshot.
P0133 releases the same second join before either direct Console writer prints the append.
P0134 releases the same second join before a proven Console wrapper receives the append.
P0135 releases the same second join in a directly returned append.
P0136 adopts the third join in a direct scalar initializer.
P0137 adopts the third join in a complete assignment to an owned scalar.
P0138 releases the third join after a standalone call returns.
P0139 releases the third join after either direct Console writer returns.
P0140 releases the third join after either proven Console wrapper returns.
P0141 releases the third join after a complete scalar append installs its result.
P0142 releases the third join when the append initializes a scalar snapshot.
P0143 releases the third join before either direct Console writer prints the append.
P0144 releases the third join before either proven Console wrapper receives the append.
P0145 releases the third join in a directly returned append.
P0146 adopts the fourth join in a direct scalar initializer.
P0147 adopts the fourth join in a complete assignment to an owned scalar.
P0148 releases the fourth join after a standalone call returns.
P0149 releases the fourth join after direct Console output.
P0150 releases the fourth join after either proven Console wrapper returns.
P0151 releases the fourth join after a complete scalar append installs its result.
P0152 releases the fourth join when the append initializes a scalar snapshot.
P0153 releases the fourth join when either Console writer prints the append.
P0154 releases the fourth join before either proven Console wrapper receives the append.
P0155 releases the fourth join in a directly returned append.
P0156 releases whichever fourth join a directly returned append selects.
P0157 releases the fourth join only when selected over a borrowed identity result.
The real generated C, allocator and unchanged checked harness are used throughout.
"""

import json
import os
from pathlib import Path
import subprocess
import tempfile
import time


ROOT = Path(__file__).resolve().parents[2]
COMMON = '''
func string owned() { string result = "owned"; return result; }
func string borrowed(string source) { return source; }
'''


def argument_release(consumer, leading_args="", call="@entry@owned()"):
    return (f"{{constchar*dreamOwnedArgument0={call};"
            f"{consumer}({leading_args}dreamOwnedArgument0);dr_release((void*)dreamOwnedArgument0);}}")


ARGUMENT_RELEASE = argument_release("@entry@view")
APPEND_RELEASE = argument_release("__dream_string_append", "&text,")
TRIPLE_JOINS = COMMON + '''
func string joined() {
    string text = "inner-";
    return (text += owned());
}
func string nested() {
    string text = "outer-";
    return (text += joined());
}
func string extended() {
    string text = "third-";
    return (text += nested());
}
'''
QUADRUPLE_JOINS = TRIPLE_JOINS + '''
func string fourth() {
    string text = "start-";
    return (text += extended());
}
'''


TWO_IDENTITY_JOINS = COMMON + '''
func string join(string source) {
    string result = "left-";
    return (result += borrowed(source));
}
func string combine(string source) {
    string target = "start-";
    return (target += join(source));
}
'''


CASES = [
    {
        "name": "mixed_fourth_identity_parameter_join_append_return",
        "releases": 97, "live": 16,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func string fourth(string source) {
    string result = "fourth-";
    return (result += extend(source));
}
func string finish(string source, bool first) {
    string destination = "outer-";
    string spare = source;
    return (destination += (first ? fourth(spare) : borrowed(source)));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 16; i++) {
        Console.WriteLine(finish(backing, i % 2 == 0));
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("outer-fourth-third-start-left-seed\n"
                   "outer-seed\n") * 8 + "seed\n",
        "c": ["{constchar*__dream_return_0=(first?__dream_string_append_owned("
              "&destination,@entry@fourth(spare)):__dream_string_append("
              "&destination,@entry@borrowed(source)));"
              "dr_release(spare);return__dream_return_0;}"],
    },
    {
        "name": "conditional_fourth_identity_parameter_join_append_return",
        "releases": 161, "live": 16,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func string fourth(string source) {
    string result = "fourth-";
    return (result += extend(source));
}
func string alternate(string source) {
    string result = "alternate-";
    return (result += extend(source));
}
func string finish(string source, bool first) {
    string destination = "outer-";
    string spare = source;
    return (destination += (first ? fourth(spare) : alternate(spare)));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 16; i++) {
        Console.WriteLine(finish(backing, i % 2 == 0));
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("outer-fourth-third-start-left-seed\n"
                   "outer-alternate-third-start-left-seed\n") * 8 + "seed\n",
        "c": ["{constchar*__dream_return_0=__dream_string_append_owned("
              "&destination,(first?@entry@fourth(spare):@entry@alternate(spare)));"
              "dr_release(spare);return__dream_return_0;}"],
    },
    {
        "name": "fourth_identity_parameter_join_append_return",
        "releases": 161, "live": 16,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func string fourth(string source) {
    string result = "fourth-";
    return (result += extend(source));
}
func string finish(string source) {
    string destination = "outer-";
    string spare = source;
    return (destination += fourth(spare));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 16; i++) {
        Console.WriteLine(finish(backing));
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": "outer-fourth-third-start-left-seed\n" * 16 + "seed\n",
        "c": ["{constchar*__dream_return_0=__dream_string_append_owned(&destination,@entry@fourth(spare));"
              "dr_release(spare);return__dream_return_0;}",
              "return__dream_string_append_owned(&result,@entry@extend(source));",
              "return__dream_string_append(&result,@entry@borrowed(source));",
              "dr_console_writeln(@entry@finish(backing));"],
    },
    {
        "name": "third_identity_parameter_join_append_return",
        "releases": 129, "live": 16,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func string finish(string source) {
    string destination = "outer-";
    string spare = source;
    return (destination += extend(spare));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 16; i++) {
        Console.WriteLine(finish(backing));
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": "outer-third-start-left-seed\n" * 16 + "seed\n",
        "c": ["{constchar*__dream_return_0=__dream_string_append_owned(&destination,@entry@extend(spare));"
              "dr_release(spare);return__dream_return_0;}",
              "return__dream_string_append_owned(&result,@entry@combine(source));",
              "return__dream_string_append_owned(&target,@entry@join(source));",
              "return__dream_string_append(&result,@entry@borrowed(source));"],
    },
    {
        "name": "third_identity_parameter_join_append_wrapper",
        "releases": 121, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func void showText(string source) { Console.Write(source); }
func void view(string source) { Console.WriteLine(source); }
func void exercise() {
    string backing = "seed";
    string missing;
    for (int i = 0; i < 8; i++) {
        string text = "target-";
        showText(text += extend(backing));
        Console.Write("|");
        view(text += extend(missing));
        Console.WriteLine(text);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("target-third-start-left-seed|target-third-start-left-seedthird-start-left-\n"
                   "target-third-start-left-seedthird-start-left-\n") * 8 + "seed\n",
        "c": ["@entry@showText(__dream_string_append_owned(&text,@entry@extend(backing)));",
              "@entry@view(__dream_string_append_owned(&text,@entry@extend(missing)));",
              "__dream_string_append_owned(&result,@entry@combine(source));"],
    },
    {
        "name": "third_identity_parameter_join_append_console",
        "releases": 121, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func void exercise() {
    string backing = "seed";
    string missing;
    for (int i = 0; i < 8; i++) {
        string text = "target-";
        Console.Write(text += extend(backing));
        Console.Write("|");
        Console.WriteLine(text += extend(missing));
        Console.WriteLine(text);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("target-third-start-left-seed|target-third-start-left-seedthird-start-left-\n"
                   "target-third-start-left-seedthird-start-left-\n") * 8 + "seed\n",
        "c": ["dr_console_write(__dream_string_append_owned(&text,@entry@extend(backing)));",
              "dr_console_writeln(__dream_string_append_owned(&text,@entry@extend(missing)));",
              "__dream_string_append_owned(&result,@entry@combine(source));"],
    },
    {
        "name": "third_identity_parameter_join_snapshot",
        "releases": 161, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 16; i++) {
        string text = "target-";
        {
            string snapshot = (text += extend(backing));
            text += "!";
            Console.WriteLine(snapshot);
        }
        Console.WriteLine(text);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("target-third-start-left-seed\ntarget-third-start-left-seed!\n" * 16) + "seed\n",
        "c": ["snapshot=dream_string_copy(__dream_string_append_owned(&text,@entry@extend(backing)));",
              "__dream_string_append_owned(&result,@entry@combine(source));",
              "dr_release(snapshot);}dr_console_writeln(text);"],
    },
    {
        "name": "third_identity_parameter_join_append_operand",
        "releases": 129, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func void exercise() {
    string backing = "seed";
    string missing;
    for (int i = 0; i < 8; i++) {
        string text = "target-";
        text += extend(backing);
        Console.WriteLine(text);
        string empty = "target-";
        empty += extend(missing);
        Console.WriteLine(empty);
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "target-third-start-left-seed\ntarget-third-start-left-\nseed\n" * 8,
        "c": [argument_release("__dream_string_append", "&text,", "@entry@extend(backing)"),
              argument_release("__dream_string_append", "&empty,", "@entry@extend(missing)"),
              "__dream_string_append_owned(&result,@entry@combine(source));"],
    },
    {
        "name": "third_identity_parameter_join_wrapper",
        "releases": 97, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func void showText(string source) { Console.Write(source); }
func void showLine(string source) { Console.WriteLine(source); }
func void exercise() {
    string backing = "seed";
    string missing;
    for (int i = 0; i < 8; i++) {
        showText(extend(backing));
        Console.WriteLine(backing);
        showLine(extend(missing));
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "third-start-left-seedseed\nthird-start-left-\nseed\n" * 8,
        "c": [argument_release("@entry@showText", call="@entry@extend(backing)"),
              argument_release("@entry@showLine", call="@entry@extend(missing)"),
              "__dream_string_append_owned(&result,@entry@combine(source));"],
    },
    {
        "name": "third_identity_parameter_join_console",
        "releases": 97, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func void exercise() {
    string backing = "seed";
    string missing;
    for (int i = 0; i < 8; i++) {
        Console.Write(extend(backing));
        Console.WriteLine(backing);
        Console.WriteLine(extend(missing));
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "third-start-left-seedseed\nthird-start-left-\nseed\n" * 8,
        "c": [argument_release("dr_console_write", call="@entry@extend(backing)"),
              argument_release("dr_console_writeln", call="@entry@extend(missing)"),
              "__dream_string_append_owned(&result,@entry@combine(source));"],
    },
    {
        "name": "third_identity_parameter_join_discard",
        "releases": 97, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func void exercise() {
    string backing = "seed";
    int count = 0;
    for (int i = 0; i < 16; i++) {
        extend((++count == i + 1) ? backing : "unexpected");
    }
    Console.WriteLine(count);
    Console.WriteLine(backing);
}
exercise();
''',
        "output": "16\nseed\n",
        "c": ["dr_release((void*)@entry@extend((((++count)==(i+1))?backing:\"unexpected\")));",
              "__dream_string_append_owned(&result,@entry@combine(source));"],
    },
    {
        "name": "third_identity_parameter_join_assignment",
        "releases": 113, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 16; i++) {
        string text = "old";
        text = extend(backing);
        Console.WriteLine(text);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("third-start-left-seed\n" * 16) + "seed\n",
        "c": ["(char*)@entry@extend(backing);dr_release(text);text=__dream_owned_0;",
              "__dream_string_append_owned(&result,@entry@combine(source));"],
    },
    {
        "name": "fourth_identity_parameter_join_initializer",
        "releases": 129, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func string extendAgain(string source) {
    string result = "fourth-";
    return (result += extend(source));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 16; i++) {
        const string adopted = extendAgain(backing);
        Console.WriteLine(adopted);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("fourth-third-start-left-seed\n" * 16) + "seed\n",
        "c": ["adopted=@entry@extendAgain(backing);", "dr_release(adopted);",
              "__dream_string_append_owned(&result,@entry@extend(source));",
              "__dream_string_append_owned(&result,@entry@combine(source));",
              "__dream_string_append_owned(&target,@entry@join(source));",
              "return__dream_string_append(&result,@entry@borrowed(source));"],
    },
    {
        "name": "fourth_identity_parameter_join_console",
        "releases": 129, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func string extendAgain(string source) {
    string result = "fourth-";
    return (result += extend(source));
}
func void exercise() {
    string backing = "seed";
    string missing;
    for (int i = 0; i < 8; i++) {
        Console.Write(extendAgain(backing));
        Console.WriteLine(backing);
        Console.WriteLine(extendAgain(missing));
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "fourth-third-start-left-seedseed\nfourth-third-start-left-\nseed\n" * 8,
        "c": [argument_release("dr_console_write", call="@entry@extendAgain(backing)"),
              argument_release("dr_console_writeln", call="@entry@extendAgain(missing)"),
              "__dream_string_append_owned(&result,@entry@extend(source));"],
    },
    {
        "name": "fourth_identity_parameter_join_wrapper",
        "releases": 129, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func string extendAgain(string source) {
    string result = "fourth-";
    return (result += extend(source));
}
func void showText(string source) { Console.Write(source); }
func void showLine(string source) { Console.WriteLine(source); }
func void exercise() {
    string backing = "seed";
    string missing;
    for (int i = 0; i < 8; i++) {
        showText(extendAgain(backing));
        Console.WriteLine(backing);
        showLine(extendAgain(missing));
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "fourth-third-start-left-seedseed\nfourth-third-start-left-\nseed\n" * 8,
        "c": [argument_release("@entry@showText", call="@entry@extendAgain(backing)"),
              argument_release("@entry@showLine", call="@entry@extendAgain(missing)"),
              "__dream_string_append_owned(&result,@entry@extend(source));"],
    },
    {
        "name": "fourth_identity_parameter_join_discard",
        "releases": 129, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func string extendAgain(string source) {
    string result = "fourth-";
    return (result += extend(source));
}
func void exercise() {
    string backing = "seed";
    int count = 0;
    for (int i = 0; i < 16; i++) {
        extendAgain((++count == i + 1) ? backing : "unexpected");
    }
    Console.WriteLine(count);
    Console.WriteLine(backing);
}
exercise();
''',
        "output": "16\nseed\n",
        "c": ['dr_release((void*)@entry@extendAgain((((++count)==(i+1))?backing:"unexpected")));',
              "__dream_string_append_owned(&result,@entry@extend(source));",
              "__dream_string_append_owned(&result,@entry@combine(source));",
              "__dream_string_append_owned(&target,@entry@join(source));",
              "return__dream_string_append(&result,@entry@borrowed(source));"],
    },
    {
        "name": "fourth_identity_parameter_join_append_operand",
        "releases": 161, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func string extendAgain(string source) {
    string result = "fourth-";
    return (result += extend(source));
}
func void exercise() {
    string backing = "seed";
    string missing;
    for (int i = 0; i < 8; i++) {
        string text = "target-";
        text += extendAgain(backing);
        Console.WriteLine(text);
        string empty = "target-";
        empty += extendAgain(missing);
        Console.WriteLine(empty);
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "target-fourth-third-start-left-seed\ntarget-fourth-third-start-left-\nseed\n" * 8,
        "c": [argument_release("__dream_string_append", "&text,", "@entry@extendAgain(backing)"),
              argument_release("__dream_string_append", "&empty,", "@entry@extendAgain(missing)"),
              "__dream_string_append_owned(&result,@entry@extend(source));"],
    },
    {
        "name": "fourth_identity_parameter_join_append_console",
        "releases": 161, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func string extendAgain(string source) {
    string result = "fourth-";
    return (result += extend(source));
}
func void exercise() {
    string backing = "seed";
    string missing;
    for (int i = 0; i < 8; i++) {
        string text = "target-";
        Console.Write(text += extendAgain(backing));
        Console.WriteLine("|");
        Console.WriteLine(text);
        string empty = "target-";
        Console.WriteLine(empty += extendAgain(missing));
        Console.WriteLine(empty);
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": ("target-fourth-third-start-left-seed|\ntarget-fourth-third-start-left-seed\n"
                   "target-fourth-third-start-left-\ntarget-fourth-third-start-left-\nseed\n") * 8,
        "c": ["dr_console_write(__dream_string_append_owned(&text,@entry@extendAgain(backing)));",
              "dr_console_writeln(__dream_string_append_owned(&empty,@entry@extendAgain(missing)));",
              "__dream_string_append_owned(&result,@entry@extend(source));"],
    },
    {
        "name": "fourth_identity_parameter_join_wrapper_append",
        "releases": 161, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func string extendAgain(string source) {
    string result = "fourth-";
    return (result += extend(source));
}
func void showText(string source) { Console.Write(source); }
func void view(string source) { Console.WriteLine(source); }
func void exercise() {
    string backing = "seed";
    string missing;
    for (int i = 0; i < 8; i++) {
        string text = "target-";
        showText(text += extendAgain(backing));
        Console.WriteLine("|");
        Console.WriteLine(text);
        string empty = "target-";
        view(empty += extendAgain(missing));
        Console.WriteLine(empty);
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": ("target-fourth-third-start-left-seed|\ntarget-fourth-third-start-left-seed\n"
                   "target-fourth-third-start-left-\ntarget-fourth-third-start-left-\nseed\n") * 8,
        "c": ["@entry@showText(__dream_string_append_owned(&text,@entry@extendAgain(backing)));",
              "@entry@view(__dream_string_append_owned(&empty,@entry@extendAgain(missing)));",
              "char*joined=__dream_string_append(slot,text);dr_release((void*)text);returnjoined;"],
    },
    {
        "name": "fourth_identity_parameter_join_snapshot",
        "releases": 193, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func string extendAgain(string source) {
    string result = "fourth-";
    return (result += extend(source));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 16; i++) {
        string text = "target-";
        {
            string snapshot = (text += extendAgain(backing));
            text += "!";
            Console.WriteLine(snapshot);
        }
        Console.WriteLine(text);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("target-fourth-third-start-left-seed\ntarget-fourth-third-start-left-seed!\n" * 16) + "seed\n",
        "c": ["snapshot=dream_string_copy(__dream_string_append_owned(&text,@entry@extendAgain(backing)));",
              "__dream_string_append_owned(&result,@entry@extend(source));",
              "__dream_string_append_owned(&result,@entry@combine(source));",
              "dr_release(snapshot);}dr_console_writeln(text);"],
    },
    {
        "name": "fourth_identity_parameter_join_assignment",
        "releases": 145, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func string extendAgain(string source) {
    string result = "fourth-";
    return (result += extend(source));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 16; i++) {
        string text = "old";
        text = extendAgain(backing);
        Console.WriteLine(text);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("fourth-third-start-left-seed\n" * 16) + "seed\n",
        "c": ["(char*)@entry@extendAgain(backing);dr_release(text);text=__dream_owned_0;",
              "__dream_string_append_owned(&result,@entry@extend(source));"],
    },
    {
        "name": "third_identity_parameter_join_initializer",
        "releases": 97, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string result = "third-";
    return (result += combine(source));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 16; i++) {
        const string adopted = extend(backing);
        Console.WriteLine(adopted);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("third-start-left-seed\n" * 16) + "seed\n",
        "c": ["adopted=@entry@extend(backing);", "dr_release(adopted);",
              "__dream_string_append_owned(&result,@entry@combine(source));",
              "__dream_string_append_owned(&target,@entry@join(source));",
              "return__dream_string_append(&result,@entry@borrowed(source));"],
    },
    {
        "name": "nested_identity_parameter_join_append_return",
        "releases": 97, "live": 16,
        "source": TWO_IDENTITY_JOINS + '''
func string extend(string source) {
    string destination = "outer-";
    string spare = source;
    return (destination += combine(spare));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 16; i++) {
        Console.WriteLine(extend(backing));
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": "outer-start-left-seed\n" * 16 + "seed\n",
        "c": ["{constchar*__dream_return_0=__dream_string_append_owned(&destination,@entry@combine(spare));"
              "dr_release(spare);return__dream_return_0;}",
              "return__dream_string_append_owned(&target,@entry@join(source));",
              "return__dream_string_append(&result,@entry@borrowed(source));"],
    },
    {
        "name": "nested_identity_parameter_join_wrapper_append",
        "releases": 89, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func void view(string source) { Console.Write(source); }
func void line(string source) { Console.WriteLine(source); }
func void exercise() {
    string backing = "seed";
    string missing;
    for (int i = 0; i < 8; i++) {
        string text = "target-";
        view(text += combine(backing));
        Console.Write("|");
        line(text += combine(missing));
        Console.WriteLine(text);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("target-start-left-seed|target-start-left-seedstart-left-\n"
                   "target-start-left-seedstart-left-\n") * 8 + "seed\n",
        "c": ["@entry@view(__dream_string_append_owned(&text,@entry@combine(backing)));",
              "@entry@line(__dream_string_append_owned(&text,@entry@combine(missing)));",
              "__dream_string_append_owned(&target,@entry@join(source));"],
    },
    {
        "name": "nested_identity_parameter_join_append_console",
        "releases": 89, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func void exercise() {
    string backing = "seed";
    string missing;
    for (int i = 0; i < 8; i++) {
        string text = "target-";
        Console.Write(text += combine(backing));
        Console.Write("|");
        Console.WriteLine(text += combine(missing));
        Console.WriteLine(text);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("target-start-left-seed|target-start-left-seedstart-left-\n"
                   "target-start-left-seedstart-left-\n") * 8 + "seed\n",
        "c": ["dr_console_write(__dream_string_append_owned(&text,@entry@combine(backing)));",
              "dr_console_writeln(__dream_string_append_owned(&text,@entry@combine(missing)));",
              "__dream_string_append_owned(&target,@entry@join(source));"],
    },
    {
        "name": "nested_identity_parameter_join_snapshot",
        "releases": 129, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 16; i++) {
        string text = "target-";
        {
            string snapshot = (text += combine(backing));
            text += "!";
            Console.WriteLine(snapshot);
        }
        Console.WriteLine(text);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("target-start-left-seed\ntarget-start-left-seed!\n" * 16) + "seed\n",
        "c": ["snapshot=dream_string_copy(__dream_string_append_owned(&text,@entry@combine(backing)));",
              "__dream_string_append_owned(&target,@entry@join(source));",
              "dr_release(snapshot);}dr_console_writeln(text);"],
    },
    {
        "name": "nested_identity_parameter_join_append_operand",
        "releases": 97, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func void exercise() {
    string backing = "seed";
    string missing;
    for (int i = 0; i < 8; i++) {
        string text = "target-";
        text += combine(backing);
        Console.WriteLine(text);
        string empty = "target-";
        empty += combine(missing);
        Console.WriteLine(empty);
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "target-start-left-seed\ntarget-start-left-\nseed\n" * 8,
        "c": [argument_release("__dream_string_append", "&text,", "@entry@combine(backing)"),
              argument_release("__dream_string_append", "&empty,", "@entry@combine(missing)"),
              "__dream_string_append_owned(&target,@entry@join(source));"],
    },
    {
        "name": "nested_identity_parameter_join_wrapper",
        "releases": 65, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func void showText(string source) { Console.Write(source); }
func void view(string source) { Console.WriteLine(source); }
func void exercise() {
    string backing = "seed";
    string missing;
    for (int i = 0; i < 8; i++) {
        showText(combine(backing));
        Console.WriteLine(backing);
        view(combine(missing));
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "start-left-seedseed\nstart-left-\nseed\n" * 8,
        "c": [argument_release("@entry@showText", call="@entry@combine(backing)"),
              argument_release("@entry@view", call="@entry@combine(missing)"),
              "__dream_string_append_owned(&target,@entry@join(source));"],
    },
    {
        "name": "nested_identity_parameter_join_console",
        "releases": 65, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func void exercise() {
    string backing = "seed";
    string missing;
    for (int i = 0; i < 8; i++) {
        Console.Write(combine(backing));
        Console.WriteLine(backing);
        Console.WriteLine(combine(missing));
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "start-left-seedseed\nstart-left-\nseed\n" * 8,
        "c": [argument_release("dr_console_write", call="@entry@combine(backing)"),
              argument_release("dr_console_writeln", call="@entry@combine(missing)"),
              "__dream_string_append_owned(&target,@entry@join(source));"],
    },
    {
        "name": "nested_identity_parameter_join_discard",
        "releases": 65, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func void exercise() {
    string backing = "seed";
    string missing;
    for (int i = 0; i < 8; i++) {
        combine(backing);
        combine(missing);
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "seed\n" * 8,
        "c": ["dr_release((void*)@entry@combine(backing));",
              "dr_release((void*)@entry@combine(missing));",
              "__dream_string_append_owned(&target,@entry@join(source));"],
    },
    {
        "name": "nested_identity_parameter_join_assignment",
        "releases": 81, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 16; i++) {
        string text = "old";
        text = combine(backing);
        Console.WriteLine(text);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("start-left-seed\n" * 16) + "seed\n",
        "c": ["(char*)@entry@combine(backing);dr_release(text);text=__dream_owned_0;",
              "__dream_string_append_owned(&target,@entry@join(source));"],
    },
    {
        "name": "nested_identity_parameter_join_initializer",
        "releases": 65, "live": 0,
        "source": TWO_IDENTITY_JOINS + '''
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 16; i++) {
        string adopted = combine(backing);
        Console.WriteLine(adopted);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("start-left-seed\n" * 16) + "seed\n",
        "c": ["adopted=@entry@combine(backing);", "dr_release(adopted);",
              "__dream_string_append_owned(&target,@entry@join(source));",
              "return__dream_string_append(&result,@entry@borrowed(source));"],
    },
    {
        "name": "identity_parameter_join_append_return",
        "releases": 65, "live": 16,
        "source": COMMON + '''
func string join(string source) {
    string result = "left-";
    return (result += borrowed(source));
}
func string combine(string source) {
    string target = "start-";
    string local = source;
    return (target += join(local));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 16; i++) {
        Console.WriteLine(combine(backing));
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("start-left-seed\n" * 16) + "seed\n",
        "c": ["{constchar*__dream_return_0=__dream_string_append_owned(&target,@entry@join(local));"
              "dr_release(local);return__dream_return_0;}",
              "return__dream_string_append(&result,@entry@borrowed(source));"],
    },
    {
        "name": "identity_parameter_join_append_wrapper",
        "releases": 57, "live": 0,
        "source": COMMON + '''
func string join(string source) {
    string result = "left-";
    return (result += borrowed(source));
}
func void showText(string source) { Console.Write(source); }
func void view(string source) { Console.WriteLine(source); }
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 8; i++) {
        string text = "start-";
        showText(text += join(backing));
        Console.Write("|");
        view(text += join(backing));
        Console.WriteLine(text);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("start-left-seed|start-left-seedleft-seed\nstart-left-seedleft-seed\n" * 8) + "seed\n",
        "c": ["@entry@showText(__dream_string_append_owned(&text,@entry@join(backing)));",
              "@entry@view(__dream_string_append_owned(&text,@entry@join(backing)));",
              "return__dream_string_append(&result,@entry@borrowed(source));"],
    },
    {
        "name": "identity_parameter_join_append_console",
        "releases": 57, "live": 0,
        "source": COMMON + '''
func string join(string source) {
    string result = "left-";
    return (result += borrowed(source));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 8; i++) {
        string text = "start-";
        Console.Write(text += join(backing));
        Console.Write("|");
        Console.WriteLine(text += join(backing));
        Console.WriteLine(text);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("start-left-seed|start-left-seedleft-seed\nstart-left-seedleft-seed\n" * 8) + "seed\n",
        "c": ["dr_console_write(__dream_string_append_owned(&text,@entry@join(backing)));",
              "dr_console_writeln(__dream_string_append_owned(&text,@entry@join(backing)));",
              "return__dream_string_append(&result,@entry@borrowed(source));"],
    },
    {
        "name": "identity_parameter_join_snapshot",
        "releases": 49, "live": 0,
        "source": COMMON + '''
func string join(string source) {
    string result = "left-";
    return (result += borrowed(source));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 8; i++) {
        string text = "start-";
        {
            string snapshot = (text += join(backing));
            text += "!";
            Console.WriteLine(snapshot);
        }
        Console.WriteLine(text);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": ("start-left-seed\nstart-left-seed!\n" * 8) + "seed\n",
        "c": ["snapshot=dream_string_copy(__dream_string_append_owned(&text,@entry@join(backing)));",
              "return__dream_string_append(&result,@entry@borrowed(source));"],
    },
    {
        "name": "identity_parameter_append_operand",
        "releases": 33, "live": 0,
        "source": COMMON + '''
func string join(string source) {
    string result = "left-";
    return (result += borrowed(source));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 8; i++) {
        string text = "start-";
        text += join(backing);
        Console.WriteLine(text);
    }
    Console.WriteLine(backing);
}
exercise();
''',
        "output": "start-left-seed\n" * 8 + "seed\n",
        "c": [argument_release("__dream_string_append", "&text,", "@entry@join(backing)"),
              "return__dream_string_append(&result,@entry@borrowed(source));"],
    },
    {
        "name": "identity_parameter_append_wrapper",
        "releases": 17, "live": 0,
        "source": COMMON + '''
func string join(string source) {
    string text = "left-";
    return (text += borrowed(source));
}
func void view(string value) { Console.Write(value); }
func void line(string value) { Console.WriteLine(value); }
func void exercise() {
    string backing = "seed";
    string absent;
    for (int i = 0; i < 4; i++) {
        view(join(backing));
        line(join(absent));
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "left-seedleft-\nseed\n" * 4,
        "c": [argument_release("@entry@view", call="@entry@join(backing)"),
              argument_release("@entry@line", call="@entry@join(absent)"),
              "return__dream_string_append(&text,@entry@borrowed(source));"],
    },
    {
        "name": "identity_parameter_append_console",
        "releases": 17, "live": 0,
        "source": COMMON + '''
func string join(string source) {
    string text = "left-";
    return (text += borrowed(source));
}
func void exercise() {
    string backing = "seed";
    string absent;
    for (int i = 0; i < 4; i++) {
        Console.Write(join(backing));
        Console.WriteLine(join(absent));
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "left-seedleft-\nseed\n" * 4,
        "c": [argument_release("dr_console_write", call="@entry@join(backing)"),
              argument_release("dr_console_writeln", call="@entry@join(absent)"),
              "return__dream_string_append(&text,@entry@borrowed(source));"],
    },
    {
        "name": "identity_parameter_append_discard",
        "releases": 17, "live": 0,
        "source": COMMON + '''
func string join(string source) {
    string text = "left-";
    return (text += borrowed(source));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 8; i++) {
        join(backing);
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "seed\n" * 8,
        "c": ["dr_release((void*)@entry@join(backing));",
              "return__dream_string_append(&text,@entry@borrowed(source));"],
    },
    {
        "name": "identity_parameter_append_assignment",
        "releases": 17, "live": 0,
        "source": COMMON + '''
func string join(string source) {
    string text = "x";
    return (text += borrowed(source));
}
func void exercise() {
    string text = "seed";
    for (int i = 0; i < 8; i++) {
        text = join(text);
        Console.WriteLine(text);
    }
}
exercise();
''',
        "output": "".join("x" * i + "seed\n" for i in range(1, 9)),
        "c": ["(char*)@entry@join(text);dr_release(text);text=__dream_owned_0;",
              "return__dream_string_append(&text,@entry@borrowed(source));"],
    },
    {
        "name": "identity_parameter_append_initializer",
        "releases": 18, "live": 0,
        "source": COMMON + '''
func string join(string prefix, string source) {
    string text = prefix;
    return (text += borrowed(source));
}
func void exercise() {
    string prefix = "left-";
    string backing = "seed";
    for (int i = 0; i < 8; i++) {
        { string snapshot = join(prefix, backing); Console.WriteLine(snapshot); }
        Console.Write(prefix);
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "left-seed\nleft-seed\n" * 8,
        "c": ["snapshot=@entry@join(prefix,backing);", "dr_release(snapshot);",
              "return__dream_string_append(&text,@entry@borrowed(source));"],
    },
    {
        "name": "identity_parameter_append_return_cleanup",
        "releases": 17, "live": 8,
        "source": COMMON + '''
func string join(string source) {
    string text = "left-";
    const string spare = "spare";
    return (text += borrowed(source));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 8; i++) {
        Console.WriteLine(join(backing));
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "left-seed\nseed\n" * 8,
        "c": ["__dream_return_0=__dream_string_append(&text,@entry@borrowed(source));"
              "dr_release(spare);return__dream_return_0;"],
    },
    {
        "name": "conditional_identity_parameter_append_return_cleanup",
        "releases": 17, "live": 8,
        "source": COMMON + '''
func string join(bool first, string source) {
    string text = "left-";
    const string spare = "spare";
    return (text += (first ? borrowed(source) : "!"));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 8; i++) {
        Console.WriteLine(join(i % 2 == 0, backing));
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "left-seed\nseed\nleft-!\nseed\n" * 4,
        "c": ['__dream_return_0=__dream_string_append(&text,(first?@entry@borrowed(source):"!"));'
              'dr_release(spare);return__dream_return_0;'],
    },
    {
        "name": "conditional_identity_append_return_cleanup",
        "releases": 16, "live": 8,
        "source": COMMON + '''
func string join(bool first) {
    string text = "left-";
    const string suffix = "seed";
    return (text += (first ? borrowed(suffix) : borrowed(text)));
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        Console.WriteLine(join(i % 2 == 0));
    }
}
exercise();
''',
        "output": "left-seed\nleft-left-\n" * 4,
        "c": ["__dream_return_0=__dream_string_append(&text,"
              "(first?@entry@borrowed(suffix):@entry@borrowed(text)));"
              "dr_release(suffix);return__dream_return_0;"],
    },
    {
        "name": "conditional_parameter_append_return_cleanup",
        "releases": 17, "live": 8,
        "source": '''
func string join(bool first, string source) {
    string text = "left-";
    const string spare = "spare";
    return (text += (first ? source : "!"));
}
func void exercise() {
    string backing = "seed";
    for (int i = 0; i < 8; i++) {
        Console.WriteLine(join(i % 2 == 0, backing));
        Console.WriteLine(backing);
    }
}
exercise();
''',
        "output": "left-seed\nseed\nleft-!\nseed\n" * 4,
        "c": ['__dream_return_0=__dream_string_append(&text,(first?source:"!"));'
              'dr_release(spare);return__dream_return_0;'],
    },
    {
        "name": "conditional_local_append_return_cleanup",
        "releases": 16, "live": 8,
        "source": '''
func string join(bool first) {
    string text = "left-";
    const string suffix = "seed";
    return (text += (first ? suffix : text));
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        Console.WriteLine(join(i % 2 == 0));
    }
}
exercise();
''',
        "output": "left-seed\nleft-left-\n" * 4,
        "c": ["__dream_return_0=__dream_string_append(&text,(first?suffix:text));"
              "dr_release(suffix);return__dream_return_0;"],
    },
    {
        "name": "conditional_literal_append_return_cleanup",
        "releases": 16, "live": 8,
        "source": '''
func string join(bool first) {
    string text = "left-";
    const string spare = "spare";
    return (text += (first ? "one" : "two"));
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        Console.WriteLine(join(i % 2 == 0));
    }
}
exercise();
''',
        "output": "left-one\nleft-two\n" * 4,
        "c": ['__dream_return_0=__dream_string_append(&text,(first?"one":"two"));'
              'dr_release(spare);return__dream_return_0;'],
    },
    {
        "name": "literal_append_return_cleanup",
        "releases": 16, "live": 8,
        "source": '''
func string join() {
    string text = "left-";
    const string spare = "spare";
    return (text += "suffix");
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        Console.WriteLine(join());
    }
}
exercise();
''',
        "output": "left-suffix\n" * 8,
        "c": ['__dream_return_0=__dream_string_append(&text,"suffix");'
              'dr_release(spare);return__dream_return_0;'],
    },
    {
        "name": "borrowed_parameter_append_return_cleanup",
        "releases": 17, "live": 8,
        "source": '''
func string join(string source) {
    string text = "left-";
    const string spare = "spare";
    return (text += source);
}
func void exercise() {
    string input = "seed";
    for (int i = 0; i < 8; i++) {
        Console.WriteLine(join(input));
        Console.WriteLine(input);
    }
}
exercise();
''',
        "output": "left-seed\nseed\n" * 8,
        "c": ["__dream_return_0=__dream_string_append(&text,source);"
              "dr_release(spare);return__dream_return_0;"],
    },
    {
        "name": "named_local_append_return_cleanup",
        "releases": 16, "live": 8,
        "source": '''
func string join() {
    string text = "left-";
    const string prefix = "seed";
    return (text += prefix);
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        Console.WriteLine(join());
    }
}
exercise();
''',
        "output": "left-seed\n" * 8,
        "c": ["__dream_return_0=__dream_string_append(&text,prefix);"
              "dr_release(prefix);return__dream_return_0;"],
    },
    {
        "name": "borrowed_append_return_cleanup",
        "releases": 16, "live": 8,
        "source": COMMON + '''
func string join() {
    string text = "left-";
    const string prefix = "seed";
    return (text += borrowed(prefix));
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        Console.WriteLine(join());
    }
}
exercise();
''',
        "output": "left-seed\n" * 8,
        "c": ["__dream_return_0=__dream_string_append(&text,@entry@borrowed(prefix));"
              "dr_release(prefix);return__dream_return_0;"],
    },
    {
        "name": "append_return_local_cleanup",
        "releases": 88, "live": 8,
        "source": TRIPLE_JOINS + '''
func string fourth(string prefix) {
    string text = prefix;
    return (text += extended());
}
func string fifth() {
    string text = "left-";
    const string source = "seed-";
    return (text += fourth(source));
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        Console.WriteLine(fifth());
    }
}
exercise();
''',
        "output": "left-seed-third-outer-inner-owned\n" * 8,
        "c": ["__dream_return_0=__dream_string_append_owned(&text,@entry@fourth(source));"
              "dr_release(source);return__dream_return_0;",
              "dr_console_writeln(@entry@fifth());"],
    },
    {
        "name": "quadruple_join_append_return",
        "releases": 80, "live": 8,
        "source": QUADRUPLE_JOINS + '''
func string fifth() {
    string text = "left-";
    return (text += fourth());
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        Console.WriteLine(fifth());
    }
}
exercise();
''',
        "output": "left-start-third-outer-inner-owned\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@fourth());",
              "dr_console_writeln(@entry@fifth());"],
    },
    *[
        {
            "name": f"quadruple_join_append_wrapper_{writer.lower()}",
            "releases": 88, "live": 0,
            "source": QUADRUPLE_JOINS + f"""
func void view(string source) {{ Console.{writer}(source); }}
func void exercise() {{
    for (int i = 0; i < 8; i++) {{
        string text = "left-";
        view(text += fourth());
        Console.WriteLine(text);
    }}
}}
exercise();
""",
            "output": ("left-start-third-outer-inner-owned" + separator + "left-start-third-outer-inner-owned\n") * 8,
            "c": ["return__dream_string_append_owned(&text,@entry@extended());",
                  "@entry@view(__dream_string_append_owned(&text,@entry@fourth()));"],
        }
        for writer, separator in (("Write", ""), ("WriteLine", "\n"))
    ],
    *[
        {
            "name": f"quadruple_join_append_console_{writer.lower()}",
            "releases": 88, "live": 0,
            "source": QUADRUPLE_JOINS + f"""
func void exercise() {{
    for (int i = 0; i < 8; i++) {{
        string text = "left-";
        Console.{writer}(text += fourth());
        Console.WriteLine(text);
    }}
}}
exercise();
""",
            "output": ("left-start-third-outer-inner-owned" + separator + "left-start-third-outer-inner-owned\n") * 8,
            "c": ["return__dream_string_append_owned(&text,@entry@extended());",
                  f"{runtime}(__dream_string_append_owned(&text,@entry@fourth()));"],
        }
        for writer, runtime, separator in (
            ("Write", "dr_console_write", ""),
            ("WriteLine", "dr_console_writeln", "\n"),
        )
    ],
    {
        "name": "quadruple_join_append_initializer",
        "releases": 104, "live": 0,
        "source": QUADRUPLE_JOINS + '''
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string text = "left-";
        {
            string snapshot = (text += fourth());
            text += "!";
            Console.WriteLine(snapshot);
        }
        Console.WriteLine(text);
    }
}
exercise();
''',
        "output": "left-start-third-outer-inner-owned\nleft-start-third-outer-inner-owned!\n" * 8,
        "c": [
            "return__dream_string_append_owned(&text,@entry@extended());",
            "snapshot=dream_string_copy(__dream_string_append_owned(&text,@entry@fourth()));",
        ],
    },
    {
        "name": "quadruple_join_append",
        "releases": 88, "live": 0,
        "source": QUADRUPLE_JOINS + '''
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string text = "left-";
        text += fourth();
        Console.WriteLine(text);
    }
}
exercise();
''',
        "output": "left-start-third-outer-inner-owned\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@extended());",
              argument_release("__dream_string_append", "&text,", "@entry@fourth()")],
    },
    {
        "name": "quadruple_join_discard",
        "releases": 72, "live": 0,
        "source": QUADRUPLE_JOINS + '''
func void exercise() {
    for (int i = 0; i < 8; i++) {
        fourth();
    }
}
exercise();
''',
        "output": "",
        "c": ["return__dream_string_append_owned(&text,@entry@extended());",
              "dr_release((void*)@entry@fourth());"],
    },
    {
        "name": "quadruple_join_assignment",
        "releases": 73, "live": 0,
        "source": QUADRUPLE_JOINS + '''
func void exercise() {
    string target = "old";
    for (int i = 0; i < 8; i++) {
        target = fourth();
        Console.WriteLine(target);
    }
}
exercise();
''',
        "output": "start-third-outer-inner-owned\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@extended());",
              "(char*)@entry@fourth();dr_release(target);target=__dream_owned_0;"],
    },
    {
        "name": "quadruple_join_initializer",
        "releases": 72, "live": 0,
        "source": QUADRUPLE_JOINS + '''
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string snapshot = fourth();
        Console.WriteLine(snapshot);
    }
}
exercise();
''',
        "output": "start-third-outer-inner-owned\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@extended());",
              "snapshot=@entry@fourth();"],
    },
    *[
        {
            "name": f"quadruple_join_console_{writer.lower()}",
            "releases": 72, "live": 0,
            "source": QUADRUPLE_JOINS + f"""
func void exercise() {{
    for (int i = 0; i < 8; i++) {{
        Console.{writer}(fourth());
    }}
}}
exercise();
""",
            "output": ("start-third-outer-inner-owned" + separator) * 8,
            "c": ["return__dream_string_append_owned(&text,@entry@nested());",
                  "return__dream_string_append_owned(&text,@entry@extended());",
                  argument_release(runtime, call="@entry@fourth()")],
        }
        for writer, runtime, separator in (
            ("Write", "dr_console_write", ""),
            ("WriteLine", "dr_console_writeln", "\n"),
        )
    ],
    *[
        {
            "name": f"quadruple_join_wrapper_{writer.lower()}",
            "releases": 72, "live": 0,
            "source": QUADRUPLE_JOINS + f"""
func void view(string source) {{ Console.{writer}(source); }}
for (int i = 0; i < 8; i++) view(fourth());
""",
            "output": ("start-third-outer-inner-owned" + separator) * 8,
            "c": ["return__dream_string_append_owned(&text,@entry@extended());",
                  argument_release("@entry@view", call="@entry@fourth()")],
        }
        for writer, separator in (("Write", ""), ("WriteLine", "\n"))
    ],
    *[
        {
            "name": f"triple_join_append_wrapper_{writer.lower()}",
            "releases": 72, "live": 0,
            "source": TRIPLE_JOINS + f"""
func void view(string source) {{ Console.{writer}(source); }}
func void exercise() {{
    for (int i = 0; i < 8; i++) {{
        string text = "start-";
        view(text += extended());
        Console.WriteLine(text);
    }}
}}
exercise();
""",
            "output": ("start-third-outer-inner-owned" + separator + "start-third-outer-inner-owned\n") * 8,
            "c": ["return__dream_string_append_owned(&text,@entry@nested());",
                  "@entry@view(__dream_string_append_owned(&text,@entry@extended()));"],
        }
        for writer, separator in (("Write", ""), ("WriteLine", "\n"))
    ],
    *[
        {
            "name": f"triple_join_append_console_{writer.lower()}",
            "releases": 72, "live": 0,
            "source": TRIPLE_JOINS + f"""
func void exercise() {{
    for (int i = 0; i < 8; i++) {{
        string text = "start-";
        Console.{writer}(text += extended());
        Console.WriteLine(text);
    }}
}}
exercise();
""",
            "output": ("start-third-outer-inner-owned" + separator + "start-third-outer-inner-owned\n") * 8,
            "c": ["return__dream_string_append_owned(&text,@entry@nested());",
                  f"{runtime}(__dream_string_append_owned(&text,@entry@extended()));"],
        }
        for writer, runtime, separator in (
            ("Write", "dr_console_write", ""),
            ("WriteLine", "dr_console_writeln", "\n"),
        )
    ],
    {
        "name": "triple_join_append_initializer",
        "releases": 88, "live": 0,
        "source": TRIPLE_JOINS + """
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string text = "start-";
        {
            string snapshot = (text += extended());
            text += "!";
            Console.WriteLine(snapshot);
        }
        Console.WriteLine(text);
    }
}
exercise();
""",
        "output": "start-third-outer-inner-owned\nstart-third-outer-inner-owned!\n" * 8,
        "c": [
            "return__dream_string_append_owned(&text,@entry@nested());",
            "snapshot=dream_string_copy(__dream_string_append_owned(&text,@entry@extended()));",
        ],
    },
    {
        "name": "triple_join_append",
        "releases": 72, "live": 0,
        "source": TRIPLE_JOINS + """
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string text = "start-";
        text += extended();
        Console.WriteLine(text);
    }
}
exercise();
""",
        "output": "start-third-outer-inner-owned\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@nested());",
              argument_release("__dream_string_append", "&text,", "@entry@extended()")],
    },
    *[
        {
            "name": f"triple_join_console_{writer.lower()}",
            "releases": 56, "live": 0,
            "source": TRIPLE_JOINS + f"for (int i = 0; i < 8; i++) Console.{writer}(extended());\n",
            "output": ("third-outer-inner-owned" + separator) * 8,
            "c": ["return__dream_string_append_owned(&text,@entry@nested());",
                  argument_release(runtime, call="@entry@extended()")],
        }
        for writer, runtime, separator in (
            ("Write", "dr_console_write", ""),
            ("WriteLine", "dr_console_writeln", "\n"),
        )
    ],
    *[
        {
            "name": f"triple_join_wrapper_{writer.lower()}",
            "releases": 56, "live": 0,
            "source": TRIPLE_JOINS + f"""
func void view(string source) {{ Console.{writer}(source); }}
for (int i = 0; i < 8; i++) view(extended());
""",
            "output": ("third-outer-inner-owned" + separator) * 8,
            "c": ["return__dream_string_append_owned(&text,@entry@nested());",
                  argument_release("@entry@view", call="@entry@extended()")],
        }
        for writer, separator in (("Write", ""), ("WriteLine", "\n"))
    ],
    {
        "name": "triple_join_discard",
        "releases": 56, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "inner-";
    return (text += owned());
}
func string nested() {
    string text = "outer-";
    return (text += joined());
}
func string extended() {
    string text = "third-";
    return (text += nested());
}
for (int i = 0; i < 8; i++) extended();
''',
        "output": "",
        "c": ["return__dream_string_append_owned(&text,@entry@nested());",
              "dr_release((void*)@entry@extended());"],
    },
    {
        "name": "triple_join_assignment",
        "releases": 64, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "inner-";
    return (text += owned());
}
func string nested() {
    string text = "outer-";
    return (text += joined());
}
func string extended(string source) {
    string text = source;
    return (text += nested());
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string target = "start-";
        target = extended(target);
        Console.WriteLine(target);
    }
}
exercise();
''',
        "output": "start-outer-inner-owned\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@nested());",
              "(char*)@entry@extended(target);dr_release(target);target=__dream_owned_0;"],
    },
    {
        "name": "nested_join_append_return",
        "releases": 56, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "inner-";
    return (text += owned());
}
func string nested() {
    string text = "outer-";
    return (text += joined());
}
func string extended() {
    string text = "start-";
    return (text += nested());
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string snapshot = extended();
        Console.WriteLine(snapshot);
    }
}
exercise();
''',
        "output": "start-outer-inner-owned\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@nested());",
              "snapshot=@entry@extended();"],
    },
    *[
        {
            "name": f"nested_join_append_wrapper_{writer.lower()}",
            "releases": 56, "live": 0,
            "source": COMMON + '''
func string joined() {
    string text = "inner-";
    return (text += owned());
}
func string nested() {
    string text = "outer-";
    return (text += joined());
}
func void view(string source) { Console.@writer@(source); }
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string text = "start-";
        view(text += nested());
        Console.WriteLine(text);
    }
}
exercise();
'''.replace("@writer@", writer),
            "output": ("start-outer-inner-owned" + separator + "start-outer-inner-owned\n") * 8,
            "c": ["return__dream_string_append_owned(&text,@entry@joined());",
                  "@entry@view(__dream_string_append_owned(&text,@entry@nested()));"],
        }
        for writer, separator in (("Write", ""), ("WriteLine", "\n"))
    ],
    *[
        {
            "name": f"nested_join_append_console_{writer.lower()}",
            "releases": 56, "live": 0,
            "source": COMMON + '''
func string joined() {
    string text = "inner-";
    return (text += owned());
}
func string nested() {
    string text = "outer-";
    return (text += joined());
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string text = "start-";
        Console.@writer@(text += nested());
        Console.WriteLine(text);
    }
}
exercise();
'''.replace("@writer@", writer),
            "output": ("start-outer-inner-owned" + separator + "start-outer-inner-owned\n") * 8,
            "c": ["return__dream_string_append_owned(&text,@entry@joined());",
                  f"{runtime}(__dream_string_append_owned(&text,@entry@nested()));"],
        }
        for writer, runtime, separator in (
            ("Write", "dr_console_write", ""),
            ("WriteLine", "dr_console_writeln", "\n"),
        )
    ],
    {
        "name": "nested_join_discard",
        "releases": 40, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "inner-";
    return (text += owned());
}
func string nested() {
    string text = "outer-";
    return (text += joined());
}
for (int i = 0; i < 8; i++) nested();
''',
        "output": "",
        "c": ["return__dream_string_append_owned(&text,@entry@joined());",
              "dr_release((void*)@entry@nested());"],
    },
    {
        "name": "nested_join_assignment",
        "releases": 48, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "inner-";
    return (text += owned());
}
func string nested() {
    string text = "outer-";
    return (text += joined());
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string target = "old";
        target = nested();
        Console.WriteLine(target);
    }
}
exercise();
''',
        "output": "outer-inner-owned\n" * 8,
        "c": ["(char*)@entry@nested();dr_release(target);target=__dream_owned_0;"],
    },
    {
        "name": "nested_join_initializer",
        "releases": 40, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "inner-";
    return (text += owned());
}
func string nested() {
    string text = "outer-";
    return (text += joined());
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string snapshot = nested();
        Console.WriteLine(snapshot);
    }
}
exercise();
''',
        "output": "outer-inner-owned\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@joined());",
              "snapshot=@entry@nested();"],
    },
    {
        "name": "returned_join_append_return",
        "releases": 40, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "inner-";
    return (text += owned());
}
func string nested() {
    string text = "outer-";
    return (text += joined());
}
func void exercise() {
    for (int i = 0; i < 4; i++) {
        Console.Write(nested());
        Console.WriteLine(nested());
    }
}
exercise();
''',
        "output": "outer-inner-ownedouter-inner-owned\n" * 4,
        "c": ["return__dream_string_append_owned(&text,@entry@owned());",
              "return__dream_string_append_owned(&text,@entry@joined());",
              argument_release("dr_console_write", call="@entry@nested()"),
              argument_release("dr_console_writeln", call="@entry@nested()")],
    },
    {
        "name": "nested_join_wrapper",
        "releases": 40, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "inner-";
    return (text += owned());
}
func string nested() {
    string text = "outer-";
    return (text += joined());
}
func void view(string source) { Console.Write(source); }
func void line(string source) { Console.WriteLine(source); }
for (int i = 0; i < 4; i++) {
    view(nested());
    line(nested());
}
''',
        "output": "outer-inner-ownedouter-inner-owned\n" * 4,
        "c": ["return__dream_string_append_owned(&text,@entry@joined());",
              argument_release("@entry@view", call="@entry@nested()"),
              argument_release("@entry@line", call="@entry@nested()")],
    },
    {
        "name": "returned_join_append_wrapper",
        "releases": 40, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "start";
    return (text += owned());
}
func void view(string source) { Console.WriteLine(source); }
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string text = "outer-";
        view(text += joined());
        Console.WriteLine(text);
    }
}
exercise();
''',
        "output": "outer-startowned\nouter-startowned\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@owned());",
              "@entry@view(__dream_string_append_owned(&text,@entry@joined()));"],
    },
    {
        "name": "returned_join_append_unqualified_wrapper",
        "releases": 4, "live": 1,
        "source": COMMON + '''
func string joined() {
    string text = "start";
    return (text += owned());
}
func void view(string source) {
    Console.Write(source);
    Console.WriteLine(source);
}
func void exercise() {
    string text = "outer-";
    view(text += joined());
    Console.WriteLine(text);
}
exercise();
''',
        "output": "outer-startownedouter-startowned\nouter-startowned\n",
        "c": ["return__dream_string_append_owned(&text,@entry@owned());",
              "@entry@view(__dream_string_append(&text,@entry@joined()));"],
    },
    {
        "name": "returned_join_append_console",
        "releases": 40, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "start";
    return (text += owned());
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string text = "outer-";
        Console.WriteLine(text += joined());
        Console.WriteLine(text);
    }
}
exercise();
''',
        "output": "outer-startowned\nouter-startowned\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@owned());",
              "dr_console_writeln(__dream_string_append_owned(&text,@entry@joined()));"],
    },
    {
        "name": "nested_join_append_initializer",
        "releases": 72, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "inner-";
    return (text += owned());
}
func string nested() {
    string text = "outer-";
    return (text += joined());
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string text = "start-";
        {
            string snapshot = (text += nested());
            text += "!";
            Console.WriteLine(snapshot);
        }
        Console.WriteLine(text);
    }
}
exercise();
''',
        "output": "start-outer-inner-owned\nstart-outer-inner-owned!\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@joined());",
              "snapshot=dream_string_copy(__dream_string_append_owned(&text,@entry@nested()));"],
    },
    {
        "name": "returned_join_append_initializer",
        "releases": 56, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "start";
    return (text += owned());
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string text = "outer-";
        {
            string snapshot = (text += joined());
            text += "!";
            Console.WriteLine(snapshot);
        }
        Console.WriteLine(text);
    }
}
exercise();
''',
        "output": "outer-startowned\nouter-startowned!\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@owned());",
              "snapshot=dream_string_copy(__dream_string_append_owned(&text,@entry@joined()));"],
    },
    {
        "name": "returned_join_append",
        "releases": 40, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "start";
    return (text += owned());
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string text = "outer-";
        text += joined();
        Console.WriteLine(text);
    }
}
exercise();
''',
        "output": "outer-startowned\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@owned());",
              argument_release("__dream_string_append", "&text,", "@entry@joined()")],
    },
    {
        "name": "nested_join_append",
        "releases": 56, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "inner-";
    return (text += owned());
}
func string nested() {
    string text = "outer-";
    return (text += joined());
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string text = "start-";
        text += nested();
        Console.WriteLine(text);
    }
}
exercise();
''',
        "output": "start-outer-inner-owned\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@joined());",
              argument_release("__dream_string_append", "&text,", "@entry@nested()")],
    },
    {
        "name": "returned_join_wrapper",
        "releases": 24, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "start";
    return (text += owned());
}
func void view(string source) { Console.WriteLine(source); }
for (int i = 0; i < 8; i++) view(joined());
''',
        "output": "startowned\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@owned());",
              argument_release("@entry@view", call="@entry@joined()")],
    },
    {
        "name": "returned_join_console",
        "releases": 24, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "start";
    return (text += owned());
}
for (int i = 0; i < 8; i++) Console.WriteLine(joined());
''',
        "output": "startowned\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@owned());",
              argument_release("dr_console_writeln", call="@entry@joined()")],
    },
    {
        "name": "returned_join_discard",
        "releases": 24, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "start";
    return (text += owned());
}
for (int i = 0; i < 8; i++) joined();
''',
        "output": "",
        "c": ["return__dream_string_append_owned(&text,@entry@owned());",
              "dr_release((void*)@entry@joined());"],
    },
    {
        "name": "returned_join_assignment",
        "releases": 32, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "start";
    return (text += owned());
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string target = "old";
        target = joined();
        Console.WriteLine(target);
    }
}
exercise();
''',
        "output": "startowned\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@owned());",
              "(char*)@entry@joined();dr_release(target);target=__dream_owned_0;"],
    },
    {
        "name": "append_return",
        "releases": 24, "live": 0,
        "source": COMMON + '''
func string joined() {
    string text = "start";
    return (text += owned());
}
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string snapshot = joined();
        Console.WriteLine(snapshot);
    }
}
exercise();
''',
        "output": "startowned\n" * 8,
        "c": ["return__dream_string_append_owned(&text,@entry@owned());",
              "snapshot=@entry@joined();"],
    },
    {
        "name": "append_wrapper",
        "releases": 24, "live": 0,
        "source": COMMON + '''
func void view(string source) { Console.WriteLine(source); }
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string text = "start";
        view(text += owned());
        Console.WriteLine(text);
    }
}
exercise();
''',
        "output": "startowned\nstartowned\n" * 8,
        "c": ["@entry@view(__dream_string_append_owned(&text,@entry@owned()));"],
    },
    {
        "name": "append_unqualified_wrapper",
        "releases": 2, "live": 1,
        "source": COMMON + '''
func void view(string source) {
    Console.Write(source);
    Console.WriteLine(source);
}
func void exercise() {
    string text = "start";
    view(text += owned());
    Console.WriteLine(text);
}
exercise();
''',
        "output": "startownedstartowned\nstartowned\n",
        "c": ["@entry@view(__dream_string_append(&text,@entry@owned()));"],
    },
    {
        "name": "append_console",
        "releases": 24, "live": 0,
        "source": COMMON + '''
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string text = "start";
        Console.WriteLine(text += owned());
        Console.WriteLine(text);
    }
}
exercise();
''',
        "output": "startowned\nstartowned\n" * 8,
        "c": ["dr_console_writeln(__dream_string_append_owned(&text,@entry@owned()));"],
    },
    {
        "name": "append_initializer",
        "releases": 40, "live": 0,
        "source": COMMON + '''
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string text = "start";
        {
            string snapshot = (text += owned());
            text += "!";
            Console.WriteLine(snapshot);
        }
        Console.WriteLine(text);
    }
}
exercise();
''',
        "output": "startowned\nstartowned!\n" * 8,
        "c": ["snapshot=dream_string_copy(__dream_string_append_owned(&text,@entry@owned()));"],
    },
    {
        "name": "isolated_append",
        "releases": 24, "live": 0,
        "source": COMMON + '''
func void exercise() {
    for (int i = 0; i < 8; i++) {
        string text = "start";
        text += owned();
        Console.WriteLine(text);
    }
}
exercise();
''',
        "output": "startowned\n" * 8,
        "c": [APPEND_RELEASE],
    },
    {
        "name": "isolated_console_write",
        "releases": 8, "live": 0,
        "source": COMMON + 'for (int i = 0; i < 8; i++) Console.Write(owned());',
        "output": "owned" * 8,
        "c": [argument_release("dr_console_write")],
    },
    {
        "name": "isolated_console_writeln",
        "releases": 8, "live": 0,
        "source": COMMON + 'for (int i = 0; i < 8; i++) Console.WriteLine(owned());',
        "output": "owned\n" * 8,
        "c": [argument_release("dr_console_writeln")],
    },
    {
        "name": "isolated_argument",
        "releases": 8, "live": 0,
        "source": COMMON + '''
func void view(string source) { Console.WriteLine(source); }
for (int i = 0; i < 8; i++) view(owned());
''',
        "output": "owned\n" * 8,
        "c": [ARGUMENT_RELEASE, "dr_console_writeln(source);"],
    },
    {
        "name": "argument_stored_by_consumer",
        "releases": 0, "live": 1,
        "source": COMMON + '''
class Vault { static string saved; }
func void view(string source) {
    Console.WriteLine(source);
    Vault.saved = source;
}
view(owned());
Console.WriteLine(Vault.saved);
''',
        "output": "owned\nowned\n",
        "c": ["@entry@view(@entry@owned());",
              "(Vault_saved=source);", "dr_console_writeln(Vault_saved);"],
    },
    {
        "name": "argument_with_sibling",
        "releases": 0, "live": 1,
        "source": COMMON + '''
func int sibling() { Console.WriteLine("sibling"); return 7; }
func void view(string source, int number) {
    Console.WriteLine(source);
    Console.WriteLine(number);
}
view(owned(), sibling());
''',
        "output": "sibling\nowned\n7\n",
        "c": ["@entry@view(@entry@owned(),@entry@sibling());"],
    },
    {"name": "isolated_discard", "releases": 8, "live": 0,
     "source": COMMON + 'for (int i = 0; i < 8; i++) owned();',
     "output": "", "c": ["dr_release((void*)@entry@owned());"]},
    {"name": "isolated_assignment", "releases": 4, "live": 0,
     "source": COMMON + 'func void exercise() { string text = "old"; text = owned(); text = owned(); text = owned(); } exercise();',
     "output": "", "c": []},
    {
        "name": "owned_initializers", "releases": 6, "live": 0,
        "source": COMMON + '''
func string cloned(string source) { string result = source; return result; }
func string emptyResult() { const string result = ""; return result; }
func string nullResult() { string result; return result; }
func void exercise() {
    string backing = "backing";
    for (int i = 0; i < 3; i++) {
        string text = owned(); Console.WriteLine(text);
    }
    string snapshot = cloned(backing); Console.WriteLine(snapshot);
    string empty = emptyResult(); Console.WriteLine(empty);
    string absent = nullResult();
    if (absent == null) Console.WriteLine("null");
}
exercise();
''',
        "output": "owned\nowned\nowned\nbacking\n\nnull\n",
        "c": ['text=@entry@owned();',
              'snapshot=@entry@cloned(backing);',
              'empty=@entry@emptyResult();',
              'absent=@entry@nullResult();'],
    },
    {
        "name": "borrowed_initializers", "releases": 7, "live": 0,
        "source": COMMON + '''
func string literal() { return "literal"; }
class Reader {
    string value; static string shared;
    func void init(string source) { this.value = source; }
    func string read() { return this.value; }
}
func string readStatic() { return Reader.shared; }
func void exercise() {
    string backing = "backing";
    Reader reader = new Reader(backing);
    Reader.shared = backing;
    string a = literal(); string b = borrowed(backing);
    string c = reader.read(); string d = readStatic();
    Console.WriteLine(a); Console.WriteLine(b);
    Console.WriteLine(c); Console.WriteLine(d);
    string absent; Reader.shared = absent; reader.value = absent;
    backing = "changed";
    Console.WriteLine(b); Console.WriteLine(backing);
}
exercise();
''',
        "output": "literal\nbacking\nbacking\nbacking\nbacking\nchanged\n",
        "c": ['a=dream_string_copy(@entry@literal());',
              'b=dream_string_copy(@entry@borrowed(backing));',
              'c=dream_string_copy(Reader_read(((structReader*)reader)));',
              'd=dream_string_copy(@entry@readStatic());'],
    },
    {
        "name": "mixed_initializers", "releases": 4, "live": 1,
        "source": COMMON + '''
func string mixed(bool selectOwned, string source) {
    string result = "owned"; return selectOwned ? result : source;
}
func void exercise() {
    string backing = "backing";
    string a = mixed(true, backing); string b = mixed(false, backing);
    Console.WriteLine(a); Console.WriteLine(b); Console.WriteLine(backing);
}
exercise();
''',
        "output": "owned\nbacking\nbacking\n",
        "c": ['a=dream_string_copy(@entry@mixed(1,backing));',
              'b=dream_string_copy(@entry@mixed(0,backing));',
              'if(result!=__dream_return_0)dr_release(result);'],
    },
    {
        "name": "other_consumers", "releases": 7, "live": 0,
        "source": COMMON + '''
func void view(string source) { Console.WriteLine(source); }
func void exercise() {
    string text = "start";
    text = owned(); text += owned();
    Console.WriteLine(owned()); owned(); view(owned());
    Console.WriteLine(text);
}
exercise();
''',
        "output": "owned\nowned\nownedowned\n",
        "c": ['(char*)@entry@owned();dr_release(text);text=__dream_owned_0;',
              APPEND_RELEASE,
              argument_release("dr_console_writeln"),
              ARGUMENT_RELEASE,
              'dr_release((void*)@entry@owned());'],
    },
]


def command(args):
    result = subprocess.run(
        [str(arg) for arg in args], cwd=ROOT,
        env={**os.environ, "CC": "zig cc"}, capture_output=True,
        text=True, timeout=180, check=False,
    )
    if result.returncode:
        raise RuntimeError(
            f"Command failed ({result.returncode}): {args}\n"
            f"{result.stdout}{result.stderr}"
        )
    return result.stdout.replace("\r\n", "\n")


def main():
    started = time.monotonic()
    compiler = ROOT / "zig-out/bin" / ("DreamCompiler.exe" if os.name == "nt" else "DreamCompiler")
    results = []
    for case in CASES:
        for modules in (False, True):
            with tempfile.TemporaryDirectory(prefix="P0049-audit-", dir=ROOT / "build") as work:
                work = Path(work)
                source = work / "input.dr"
                text = case["source"]
                options = ["--multi-file"] if modules else []
                if modules:
                    text = "import labels;\n" + text + "\nlabels.literal();\n"
                    (work / "labels.dr").write_text(
                        'module labels; export func string literal() { return "literal"; }',
                        encoding="utf-8",
                    )
                source.write_text(text, encoding="utf-8")
                command([compiler, *options, "--dev", source])
                generated = (ROOT / "build/bin/dream.c").read_text(encoding="utf-8")
                compact = "".join(
                    "".join(line.split()) for line in generated.splitlines()
                    if not line.lstrip().startswith(("#line ", "/* Debug:"))
                )
                for expected in case["c"]:
                    expected = expected.replace("@entry@", "__dream_module_0_" if modules else "")
                    if expected not in compact:
                        raise AssertionError(f'{case["name"]}: missing generated C {expected}')
                program = work / "program.c"
                program.write_text(
                    generated.replace("../libs/", "")
                    .replace('#include "memory.h"', "")
                    .replace('#include "custom.h"', ""), encoding="utf-8",
                )
                args = [
                    "zig", "cc", "-std=c11", "-D_GNU_SOURCE", "-fsanitize=undefined",
                    f'-DDREAM_STRING_RELEASES={case["releases"]}',
                    f'-DDREAM_LIVE_BEFORE_SHUTDOWN={case["live"]}',
                    f'-DDREAM_STRING_PROGRAM="{program.as_posix()}"',
                    "-I" + str(ROOT / "src/runtime/memory"),
                    "-I" + str(ROOT / "build/libs"),
                    ROOT / "codex/c/indexed_string_harness.c",
                    ROOT / "src/runtime/extensions/custom.c",
                    ROOT / "src/runtime/io/console.c",
                    ROOT / "src/runtime/exceptions/exception.c",
                ]
                if os.name == "nt":
                    command([*args, "-target", "x86_64-linux-gnu", "-o", work / "checked-linux"])
                binary = work / ("checked.exe" if os.name == "nt" else "checked")
                command([*args, "-o", binary])
                if command([binary]) != case["output"]:
                    raise AssertionError(f'{case["name"]}: checked output differs')
                command([compiler, *options, source])
                if command([ROOT / ("dream.exe" if os.name == "nt" else "dream")]) != case["output"]:
                    raise AssertionError(f'{case["name"]}: linked output differs')
                item = {key: case[key] for key in ("name", "releases", "live")}
                item["mode"] = "module_entry" if modules else "ordinary"
                results.append(item)
                print(json.dumps(item), flush=True)
    print(json.dumps({"probes": len(results), "seconds": round(time.monotonic() - started, 3)}))


if __name__ == "__main__":
    main()
