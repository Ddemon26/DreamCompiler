# Functions

Functions in Dream are first-class constructs that encapsulate reusable code. They support type-safe parameters, return values, and local scope.

## Function Declaration Syntax

Functions are declared using the `func` keyword:

```dream
func functionName(parameters) {
    // function body
}

// With return type
func returnType functionName(parameters) {
    // function body
    return value;
}
```

## Basic Functions

### Functions with No Return Value
Functions without a return type specification return nothing (void):

```dream
func greet() {
    Console.WriteLine("Hello, World!");
}

func printSeparator() {
    Console.WriteLine("------------------------");
}

// Call the functions
greet();
printSeparator();
```

### Functions with Return Values
Specify the return type before the function name:

```dream
func int add(int a, int b) {
    return a + b;
}

func float calculateArea(float radius) {
    float pi = 3.14159;
    return pi * radius * radius;
}

func string getGreeting(string name) {
    return "Hello, " + name + "!";
}

// Using functions with return values
int sum = add(5, 3);                    // sum = 8
float area = calculateArea(2.5);        // area ≈ 19.63
string message = getGreeting("Alice");  // message = "Hello, Alice!"
```

## Checked primitive returns

Functions and instance/static methods returning `int`, `float`, `bool`, `char`, or
`string` require each explicit `return` to provide an expression of that exact type.
There is no implicit conversion at the return boundary: `func float weight() { return
1; }` is rejected; use `return 1.0;`. Arithmetic expressions keep their existing
promotion rules, and an `int`/`float` conditional expression has type `float`.
Other conditional branches must have matching types; both branches are checked.

A `void` function (including one with no written return type) accepts `return;` and
rejects `return expression;`, even when the expression calls another void function.
These checks run before C emission, including inside loops, switches, and
try/catch/finally blocks and in imported function modules. Dependency diagnostics
identify the dependency source and return line. Top-level entry-program returns
retain their existing behavior.

This checks explicit primitive returns, not whether every control-flow path returns.
Pointer/array shape checking and broader operator validation remain separate work;
async and non-primitive return contracts are outside this supported subset.

### Scoped cleanup on synchronous returns

In synchronous void functions and static/instance methods, `return;` releases
qualified owned scalar strings and scalar class locals in reverse declaration
order, including active nested scopes and for headers. Borrowed parameters, arrays
and explicit pointers stay borrowed; a caller's backing string and method receiver
survive. Unbraced returns keep cleanup conditional; normal completion keeps its
existing cleanup.

For `int`, `float`, `bool` and `char` results, P0036 evaluates the return
expression once into a temporary of the declared C result type, then performs
the same cleanup and returns the saved value. This preserves reads from local
class fields and side effects before their storage is released. A temporary is
needed only when there are qualified locals to release; its name avoids active
bindings and names in the lowered expression. No ownership transfer is needed
for these primitive values.

For a direct `return local;` of a known-owned scalar string, P0037 preserves that
local's allocation, releases the other qualified locals, and returns the saved
pointer. Parentheses and const locals follow the same rule. The returned allocation
keeps its existing lifetime until shutdown; a caller declaration still copies it
without consuming the original. This avoids releasing returned storage but does
not eliminate retained results.

For a direct string-literal result, P0038 releases all qualified locals and returns
the literal's static pointer. Parenthesized, empty and escaped literals qualify.
No result allocation or retain is needed; caller declarations still copy results.
The same conditional block and temporary-name rules apply. P0039 also qualifies
nested `?:` results when every value leaf is a string literal. Reached conditions
evaluate once before cleanup, preserving local/header/field reads and side effects;
unselected branches do not execute.

P0040 additionally qualifies conditional trees whose leaves are literals or known-
owned scalar string locals. After capturing the result once, cleanup releases an
owned candidate only when its current pointer differs from the selected pointer;
all other qualified locals are released in reverse order. This preserves exactly
one selected allocation with its original reference, including after condition
effects replace a local. Null selection retains no allocation. No result copy,
retain or consumption is added. Member, index, call and other unsupported value
leaves keep the whole return on its previous path. P0042 qualifies unchanged
borrowed scalar parameter leaves as described below.

P0041 also releases qualified locals on a direct `return parameter;` when the
scalar string parameter is unchanged throughout the function or method body.
The saved pointer keeps its caller-provided lifetime; cleanup adds no copy or
retain. Literal, empty, typed-null and managed caller storage qualify. Rebinding
anywhere in the body, even after this return or inside a loop update or nested
expression, preserves prior emission for that parameter. Same-name declarations
and unknown body nodes conservatively prevent this proof. Other parameters may
still be assigned.

P0042 applies that same whole-body proof to every borrowed scalar parameter leaf
in a conditional result tree. All value leaves must be literals, known-owned
scalar locals or proven unchanged scalar parameters, even in unselected constant
branches. Capture the selected pointer once before reverse cleanup. Only owned
local value candidates need pointer comparisons; borrowed leaves preserve their
caller backing without retaining or copying it. A write to any parameter used as
a value leaf, including a write in a condition, prevents cleanup for the entire
return. Unsupported value leaves and retained owned-result accumulation remain
separate.

P0044 also qualifies direct `return this.field;` for an actual scalar nonstatic
string field, including inherited fields, when the entire method body passes a
separate read-only proof. It captures the pointer before reverse local cleanup
without copying/retaining the result or releasing the receiver. Every write,
increment/decrement, call, constructor, console operation, custom-type/pointer/
array local, exception or await blocks this proof, even in later/unreachable code.
Only primitive scalar locals and explicitly allowed read expressions/control flow
qualify. P0045 also permits these member reads as value leaves in conditional
trees mixed with literals, known-owned locals and unchanged scalar parameters.
Every leaf must qualify; one member leaf requires the whole-body read-only proof,
including conditions and unselected branches. Capture once before cleanup and
preserve only selected owned storage. Local/struct/nested/base instance receivers
retain previous emission; type-qualified static reads are covered below. Explicit
class parameters and async instance methods are rejected by the current grammar; this pass does not add them. The caller must
keep the receiver and field backing live. See the [member contract](../development/member-return-cleanup.md).

P0047 also qualifies direct `return Type.field;` for a scalar static string field
on an unshadowed class type, including inherited/hidden owner lookup, under the
same whole-body read-only barriers. It captures the global pointer once before
reverse local cleanup, with no result copy/retain or global release. Free functions
and static/instance methods qualify; no-local readers keep direct returns. The
caller must keep incoming backing live and clear borrowed static slots before
releasing that backing. P0048 permits these static reads as conditional value
leaves mixed with proven instance/parameter/local/literal leaves. Every leaf must
qualify under the unchanged whole-body barriers; capture once and preserve only
selected owned storage. Other static qualifiers and pointer/array fields remain
outside this slice. See the
[static-field contract](../development/static-member-return-cleanup.md).

A direct `return (text += makeText());` from a synchronous string function
releases the factory operand after concatenation when `text` is an owned
local scalar string and the call passes the factory proof. The caller receives
the joined value. See the [caller ownership rules](#scalar-string-call-results)
and the [append return rule](../development/string-ownership.md#direct-append-returns-with-proven-factory-operands-p0063).

Returns inside active try/catch/finally contexts retain their previous behavior;
exception unwinding, async exits and general string/pointer/class result ownership
remain unqualified. Primitive return shape checking remains a separate limitation.
Class cleanup is qualified for fresh independent instances; aliases, class
containers, destructors and field destruction remain separate. See the bounded
[ownership checkpoint](../development/string-ownership.md).

## Parameters

### Declaration syntax and recovery

The supported scalar parameter types are `int`, `float`, `bool`, `char`, and
`string`. Custom-type parameters such as `func init(Child child) {}` are not
supported. They produce an `expected parameter type` error and an explanatory
hint before generated artifacts, in ordinary sources, module entries and imported
modules. Malformed parameter names, separators and closing parentheses also fail
with source positions. Recovery discards the invalid signature and its balanced
body so parsing can continue at the following declaration.

One primitive pointer marker is preserved in emitted parameter signatures; see
the bounded pointer contract below. Pointer argument compatibility remains
unqualified. Array parameter declarations (`int items[]`) are unsupported.
The parser recovery checks do not qualify arbitrary malformed input or implement
these additional parameter types.

### Checked primitive method arguments

Calls such as `reader.take(value)`, `Reader.take(value)`, `this.take(value)`, and
`base.take(value)` check each primitive scalar parameter (`int`, `float`, `bool`,
`char`, `string`) against the analyzed expression type before generating C. As with
free-function arguments and primitive returns, types must match exactly: an `int`
argument does not implicitly widen to a `float` parameter, and `bool`/`char` remain
distinct from `int`. Existing expression promotions still apply; `2 + 0.5` has type
`float`. A void result or `null` does not match a scalar parameter.

Resolution follows the receiver's declared type and inherited members, including
static methods reached through a simple object variable. Rejections identify the
method, one-based argument index, expected/actual types, and call position. These
checks also apply to classes in multi-file entry sources; rejected input produces
no new output artifacts. All supplied arguments are analyzed even on arity errors.

Pointer parameters are outside this rule. Array/pointer expression shapes are not
represented by the scalar type token and remain unqualified, even when their base
token matches a scalar parameter. Custom types and broader operator validation
remain separate work.
Explicit `object.init(...)` calls use the checked method path.

### Checked constructor arguments

`new Reader(value)` checks arity against the class's own instance `init` method
and checks its primitive scalar parameters with the same exact-type policy as
method calls. Diagnostics name the constructed type, argument index and expected/
actual types, at the `new` expression before output artifacts are created. Every
supplied argument is analyzed once, including excess arguments and nested calls.
These checks also apply to classes in multi-file entry sources.

Construction invokes only the class's own `init`. A derived class without one
takes zero arguments; it does not invoke an inherited `init`. Declare a local
constructor and call `base.init(...)` explicitly when needed. A class without
`init` and a zero-initialized struct also take zero arguments. Struct `init`
methods are not invoked by `new`. Arguments in these cases are errors rather
than silently ignored. A local static `init` cannot serve as a constructor;
call that static method explicitly instead.

Pointer/array parameter shapes and custom-type compatibility remain unqualified,
as with method arguments. Class field declaration initializers remain unresolved.

### Primitive pointer parameter emission

`int*`, `float*`, `bool*`, `char*`, and `string*` parameters retain their pointer
marker in free-function prototypes and definitions, static/instance methods, and
instance `init` methods. `string*` maps to C `const char **`, while `bool*` maps to
`int*`. This works in ordinary and multi-file entry sources, including inherited
methods, `this`/`base` forwarding, local construction and explicit `init` calls.

The regression borrows live primitive arrays and an `int*` alias, reads/writes
their elements and checks exact output. Callers must supply compatible storage
and keep it alive for the entire call. This adds no shape, lifetime, ownership,
bounds or null-dereference checking. Address-of and unary dereference, custom-type
parameters, multiple pointer levels, pointer returns and async paths are not
qualified by these checks.

Direct `Console.Write(p[i])` and `Console.WriteLine(p[i])` select the primitive
element format, including `%f` for float and `%c` for char parameters. String
array/pointer elements print as strings; indexing a scalar string prints a
character. This also applies to local arrays and inherited member storage in
ordinary and module-entry programs. It adds no semantic shape or bounds checks.
Scalar `string text = values[i]` declarations copy indexed storage into
their own managed allocation before normal block cleanup. See the bounded
[string ownership checkpoint](../development/string-ownership.md); other string
ownership paths and general pointer safety remain unqualified.

### Scalar string call results

A synchronous free function qualifies as a proven factory when its body declares
one scalar string local from a literal, an omitted initializer, or a scalar string
parameter, then directly returns that local. Its parameters must have primitive
scalar types. The compiler checks the actual definition, including imported
functions.

`string text = getText();` takes ownership of a proven factory's result. A complete
`text = getText();` statement does the same for an already-owned scalar string
variable, releasing its previous value after the call finishes. A standalone
`getText();` statement releases the proven factory result immediately after the
call. The call and its arguments still run, and a null result needs no storage.

A scalar declaration or a complete assignment to an owned scalar string can
also adopt a returned join when the function declares one mutable string local
as above and then returns `(local += makeText())` with a direct operand call
to a factory that returns its own local. The destination owns
the join. In an assignment, the previous value stays live until the call
finishes, unless an argument itself replaces it.
See the [declaration](../development/string-ownership.md#scalar-initializers-that-adopt-returned-joins-p0064)
and [assignment rules](../development/string-ownership.md#complete-assignments-that-adopt-returned-joins-p0065).

A synchronous string function can also consume a proven factory operand in
`return (local += fourth());` outside exception regions when `local` is an owned
scalar string and the operand returns up to four proven appends. The operand
and its arguments evaluate once. The append reads the local after argument
evaluation and releases the original join. The caller receives the installed
concatenation. See the
[direct append return rule](../development/string-ownership.md#direct-append-returns-with-four-returned-appends-p0104).

A direct return such as `return (text += borrowed(prefix));` can also clean up
owned scalar string locals after concatenation when `borrowed` only returns
its sole string parameter and the destination and backing string are owned locals.
The caller receives the concatenation. See the
[borrowed append return rule](../development/string-ownership.md#borrowed-local-operands-in-a-direct-append-return-p0106).

In `return (text += borrowed(source));`, the same identity call can read an
unchanged scalar string parameter of the append function. The synchronous
return outside exception regions releases its other visible owned scalar
string locals after concatenation, preserving the caller's argument. See the
[direct identity append rule](../development/string-ownership.md#direct-identity-append-of-a-borrowed-parameter-p0115).

If `joined(source)` declares one owned scalar string local and returns such an
append, a complete `target += joined(source);` statement can consume its result.
The target must be an owned scalar string. The append uses the target value
after the call's arguments finish, installs the concatenation, and releases the
factory result. The original borrowed backing stays live. See the
[complete append rule](../development/string-ownership.md#complete-appends-with-a-join-from-an-identity-call-p0121).

When `joinedTwice(source)` returns an append of `joined(source)` from another
owned scalar string local, the outer factory releases the first join. A complete
`target += joinedTwice(source);` statement then releases the second join after
installing the concatenation. See the
[second-join append rule](../development/string-ownership.md#complete-appends-with-a-second-join-from-an-identity-call-p0131).
A scalar initializer such as `string snapshot = (target += joinedTwice(source));`
also releases that second join. The snapshot owns a copy of the installed value.
See the
[second-join initializer rule](../development/string-ownership.md#snapshot-initializers-with-a-second-join-from-an-identity-call-p0132).

A synchronous string function can return `(target += joinedThrice(source))`
from an owned scalar local outside exception regions. When the operand is a
proven third join over a borrowed identity call, the append releases that join
after installing the concatenation. Return cleanup releases other eligible
locals and keeps the concatenation alive for the caller. See the
[third-join return rule](../development/string-ownership.md#direct-append-returns-with-a-third-join-from-an-identity-call-p0145).
The same return rule covers a proven fourth join in
`return (target += joinedFourTimes(source));`. The append reads the target after
the factory arguments run. It releases the fourth join before other local
cleanup, and the caller receives the concatenation. See the
[fourth-join return rule](../development/string-ownership.md#direct-append-returns-with-a-fourth-join-from-an-identity-call-p0155).

The operand can also select between two proven factory calls using `?:`.
Only the selected call runs, and its result is released before return cleanup.
See the [conditional factory rule](../development/string-ownership.md#direct-append-returns-with-a-conditional-factory-operand-p0156).

A returned append can also select between a proven factory and an identity
call that borrows a named string. The append releases the operand when the
factory branch runs. With the borrowed branch, cleanup follows the rules for
the backing local or parameter. See the
[mixed conditional rule](../development/string-ownership.md#direct-append-returns-with-a-mixed-conditional-operand-p0157).

In `return (text += source);`, a synchronous string function outside exception
regions can append an unchanged borrowed string parameter to an owned scalar
string local. It releases the other visible owned scalar string locals after
concatenation. The caller can still use both its original argument and the
returned join. See the
[borrowed parameter operand rule](../development/string-ownership.md#borrowed-parameters-in-a-direct-append-return-p0108).

In `return (text += "suffix");`, a synchronous string function outside
exception regions can append a literal to an owned scalar string local,
release its other visible owned scalar string locals, and return the join.
See the [literal operand rule](../development/string-ownership.md#string-literals-in-a-direct-append-return-p0109).

In `return (text += (flag ? source : "!"));`, each reached condition runs once.
A branch can select a string literal, a directly named owned scalar string local
such as the destination itself, a scalar string parameter, or a direct
synchronous string call. In a synchronous string function outside exception
regions, the return releases its other visible owned scalar string locals when
each parameter leaf is unchanged throughout the function and each call leaf
passes either a named owned scalar string local or an unchanged scalar string
parameter to a function that only returns its sole parameter.
The caller can still use the argument and returned join. See the
[conditional operand rule](../development/string-ownership.md#identity-call-leaves-that-borrow-string-parameters-p0114).

A direct scalar initializer takes ownership of a factory's final join when the
factory meets the proof with up to four returned appends. A complete assignment
to an owned scalar string adopts a factory result with up to four returned
appends and releases the current destination after the call finishes.
See the [initializer rule](../development/string-ownership.md#scalar-initializers-that-adopt-four-returned-appends-p0095)
and [assignment rule](../development/string-ownership.md#complete-assignments-that-adopt-four-returned-appends-p0096).

A declaration such as `string result = joinedFourTimes(source);` can also
adopt a fourth join built over a borrowed identity call. The factory releases
the three intermediate joins and the declaration releases the final join at
scope exit. The identity call leaves the caller's string backing live. See
the [fourth-join initializer rule](../development/string-ownership.md#scalar-initializers-that-adopt-a-fourth-join-from-an-identity-call-p0146).

A complete `target = joinedFourTimes(source);` statement can also adopt that
fourth join when the target is an owned scalar string. The call finishes before
the assignment releases the target's current value, even when an argument
replaces it during evaluation. See the
[fourth-join assignment rule](../development/string-ownership.md#complete-assignments-that-adopt-a-fourth-join-from-an-identity-call-p0147).

A standalone factory call releases the final join immediately after the call
returns when up to four returned appends meet the factory proof.
The call evaluates its arguments once. See the
[discard rule](../development/string-ownership.md#standalone-calls-that-discard-four-returned-appends-p0097).

A standalone call also releases the join when the function declares one owned
scalar string and directly returns an append of an identity call borrowing
one of its unchanged string parameters. The caller can keep using the argument
after the call. See the [identity-call discard rule](../development/string-ownership.md#standalone-calls-that-discard-a-join-from-an-identity-call-p0118).

When a factory declares its own scalar string and directly returns an append
of that first factory's join, a standalone call releases the original second
join before the next statement. Its arguments evaluate once, and the caller
can keep using the source string. See the
[second-join discard rule](../development/string-ownership.md#standalone-calls-that-discard-a-second-join-from-an-identity-call-p0128).

A complete `joinedThrice(source);` statement releases the original third
join when the factory returns. Each intermediate join is released during
the call, and the caller keeps its backing for `source`. See the
[third-join discard rule](../development/string-ownership.md#standalone-calls-that-discard-a-third-join-from-an-identity-call-p0138).

Complete `Console.Write(fourth());` and `Console.WriteLine(fourth());`
statements release the original final join after printing when up to four
returned appends meet the factory proof. See the
[Console output rule](../development/string-ownership.md#direct-console-output-of-four-returned-appends-p0098).

`Console.Write(joined(source));` and `Console.WriteLine(joined(source));`
also release the original join after printing when `joined` directly returns
an append of an identity call on its unchanged string parameter. The caller
can keep using `source`. See the
[identity-call Console output rule](../development/string-ownership.md#direct-console-output-of-a-join-from-an-identity-call-p0119).

If `joinedTwice(source)` appends the result of that first factory to its own
local string and returns the append, either direct writer prints the second
join and then releases it. The caller can still read `source`. See the
[second-join Console output rule](../development/string-ownership.md#direct-console-output-of-a-second-join-from-an-identity-call-p0129).

Either direct writer also releases the original third join after printing
`joinedThrice(source)` as its complete argument. The factory runs once and
the caller keeps its source string. See the
[third-join Console output rule](../development/string-ownership.md#direct-console-output-of-a-third-join-from-an-identity-call-p0139).

In a complete `show(getText());` statement, the caller passes the original
result and releases it after `show` returns if `show` is a synchronous void
free function with one scalar string parameter and its entire body is one
`Console.Write` or `Console.WriteLine` statement using that parameter.
The factory may return up to four proven appends. The factory arguments
evaluate once. See the
[Console wrapper rule](../development/string-ownership.md#console-wrappers-for-four-returned-appends-p0099).

A proven wrapper also receives the original second join from
`show(joinedTwice(source));`. The statement releases the join after the wrapper
returns, and the caller can still read `source`. See the
[second-join wrapper rule](../development/string-ownership.md#console-wrappers-for-a-second-join-from-an-identity-call-p0130).

The same wrapper can receive `joinedThrice(source)` as its complete argument.
The factory evaluates its arguments once and the caller releases the original
third join when the wrapper returns. See the
[third-join wrapper rule](../development/string-ownership.md#console-wrappers-for-a-third-join-from-an-identity-call-p0140).

In `show(joinedFourTimes(source));`, the same wrapper receives the original
fourth join. The caller releases it after `show` returns and can still read
`source`. See the
[fourth-join wrapper rule](../development/string-ownership.md#console-wrappers-for-a-fourth-join-from-an-identity-call-p0150).

A complete `text += fourth();` statement appends the final result of up to
four proven returned appends to an owned scalar string, then releases the
operand. The factory and its arguments run before the append reads `text`.
See the [append statement rule](../development/string-ownership.md#complete-append-statements-with-four-returned-appends-p0100).

In `string snapshot = (text += fourth());`, the append also releases the
final result of up to four proven returned appends. The snapshot receives its
own managed copy of the updated destination. See the
[append initializer rule](../development/string-ownership.md#append-initializers-with-four-returned-appends-p0101).

In `Console.WriteLine(text += fourth());` and `Console.Write(text += fourth());`,
the append releases the final result of up to four proven returned appends
before printing. Each writer reads the concatenation in the updated `text`,
which remains readable after the writer returns. See the
[Console append rule](../development/string-ownership.md#console-output-of-appends-with-four-returned-appends-p0102).

In `text += joinedTwice(source)`, the append releases a proven second join over a
borrowed identity call before either Console writer prints the result. Both
`text` and `source` remain readable after the writer returns. See the
[second-join Console append rule](../development/string-ownership.md#console-output-of-appends-with-a-second-join-from-an-identity-call-p0133).

In a complete `view(text += fourth());` statement to a proven Console
wrapper, the append releases the factory's final join from up to four proven
returned appends before the wrapper receives the new value. The destination
keeps the concatenation after the wrapper returns. See the
[wrapper append rule](../development/string-ownership.md#console-wrapper-append-arguments-with-four-returned-appends-p0103).

In `view(text += joinedTwice(source));`, the append releases a proven second
join over a borrowed identity call before a qualifying wrapper for either
Console writer receives the updated `text`. The caller can still use `source`.
See the [second-join wrapper append rule](../development/string-ownership.md#console-wrapper-append-arguments-with-a-second-join-from-an-identity-call-p0134).

`view(text += joinedThrice(source));` also releases a proven third join before
either qualifying wrapper receives the updated `text`. The factory runs once
and the caller keeps both `text` and its source backing. See the
[third-join wrapper append rule](../development/string-ownership.md#console-wrapper-append-arguments-with-a-third-join-from-an-identity-call-p0144).

Scalar string declarations initialized by other calls copy the readable result into
independent managed storage. Other call and expression contexts follow the
lifetime rules in the [string ownership checkpoint](../development/string-ownership.md).

### Single Parameters
```dream
func void printNumber(int num) {
    Console.WriteLine("Number: " + num);
}

func string makeUppercase(string text) {
    // Note: String manipulation functions would be built-in
    return text.toUpperCase(); // Conceptual - not implemented yet
}
```

### Multiple Parameters
```dream
func int multiply(int x, int y) {
    return x * y;
}

func string formatName(string first, string last) {
    return last + ", " + first;
}

func bool isInRange(int value, int min, int max) {
    return value >= min && value <= max;
}

// Function calls
int product = multiply(7, 6);                    // 42
string formatted = formatName("John", "Doe");    // "Doe, John"
bool inRange = isInRange(15, 10, 20);           // true
```

### Different Parameter Types
```dream
func string formatUser(string name, int age, bool isActive) {
    string status = isActive ? "active" : "inactive";
    return name + " (age " + age + ") - " + status;
}

func float calculateBMI(float weight, float height) {
    return weight / (height * height);
}

// Usage
string userInfo = formatUser("Alice", 30, true);
// Result: "Alice (age 30) - active"

float bmi = calculateBMI(70.0, 1.75);  // BMI calculation
```

## Advanced Function Features

### Function Overloading (Not Yet Implemented)
Currently, function names must be unique. Future versions may support overloading:

```dream
// This is planned for future versions:
// func int add(int a, int b) { return a + b; }
// func float add(float a, float b) { return a + b; }

// Current workaround - use descriptive names:
func int addIntegers(int a, int b) { return a + b; }
func float addFloats(float a, float b) { return a + b; }
```

### Recursive Functions
Functions can call themselves:

```dream
func int factorial(int n) {
    if (n <= 1) {
        return 1;
    }
    return n * factorial(n - 1);
}

func int fibonacci(int n) {
    if (n <= 1) {
        return n;
    }
    return fibonacci(n - 1) + fibonacci(n - 2);
}

// Usage
int fact5 = factorial(5);    // 120
int fib8 = fibonacci(8);     // 21
```

### Functions with Arrays
Array parameters and returns are future syntax. The following examples are
illustrative and do not compile with the current parameter grammar:

```dream
func int sum(int numbers[], int length) {
    int total = 0;
    for (int i = 0; i < length; i++) {
        total += numbers[i];
    }
    return total;
}

func float average(int numbers[], int length) {
    int total = sum(numbers, length);
    return (float)total / length;
}

// Usage
int scores[5];
scores[0] = 85; scores[1] = 92; scores[2] = 78; scores[3] = 95; scores[4] = 88;

int totalScore = sum(scores, 5);        // 438
float avgScore = average(scores, 5);    // 87.6
```

## Variable Scope in Functions

### Local Variables
Variables declared inside functions are local:

```dream
func int calculate() {
    int localVar = 10;      // Local to this function
    int result = localVar * 2;
    return result;
}

func void example() {
    int value = calculate(); // value = 20
    // localVar is not accessible here
}
```

### Parameter Scope
Parameters are local to the function:

```dream
func int processValue(int input) {
    input = input * 2;      // Modifies local copy
    return input;
}

func void testScope() {
    int original = 5;
    int doubled = processValue(original);
    // original is still 5 (pass by value)
    // doubled is 10
}
```

### Global Variable Access
Functions can access global variables:

```dream
int globalCounter = 0;

func void incrementCounter() {
    globalCounter++;        // Modifies global variable
}

func int getCounter() {
    return globalCounter;   // Reads global variable
}
```

## Function Examples

### Mathematical Functions
```dream
func float power(float base, int exponent) {
    if (exponent == 0) return 1.0;
    if (exponent == 1) return base;
    
    float result = 1.0;
    for (int i = 0; i < exponent; i++) {
        result *= base;
    }
    return result;
}

func int gcd(int a, int b) {
    while (b != 0) {
        int temp = b;
        b = a % b;
        a = temp;
    }
    return a;
}

func bool isPrime(int num) {
    if (num < 2) return false;
    for (int i = 2; i * i <= num; i++) {
        if (num % i == 0) return false;
    }
    return true;
}
```

### String Processing Functions
```dream
func int stringLength(string str) {
    // This would use built-in string length functionality
    // Simplified example
    int length = 0;
    // Implementation would count characters
    return length;
}

func string concatenateThree(string a, string b, string c) {
    return a + b + c;
}

func string repeat(string str, int times) {
    string result = "";
    for (int i = 0; i < times; i++) {
        result = result + str;
    }
    return result;
}

// Usage
string repeated = repeat("Hi! ", 3);  // "Hi! Hi! Hi! "
string combined = concatenateThree("Hello", " ", "World");  // "Hello World"
```

### Utility Functions
```dream
func int min(int a, int b) {
    return a < b ? a : b;
}

func int max(int a, int b) {
    return a > b ? a : b;
}

func int clamp(int value, int minVal, int maxVal) {
    return min(max(value, minVal), maxVal);
}

func bool isEven(int num) {
    return num % 2 == 0;
}

func bool isOdd(int num) {
    return !isEven(num);
}

// Usage examples
int smaller = min(10, 5);           // 5
int clamped = clamp(15, 0, 10);     // 10
bool even = isEven(8);              // true
```

## Input/Output Functions

### Console Interaction
```dream
func string getUserName() {
    Console.Write("Enter your name: ");
    return Console.ReadLine();
}

func int getUserAge() {
    Console.Write("Enter your age: ");
    string input = Console.ReadLine();
    // Note: String to int conversion would need built-in support
    return parseInteger(input);  // Conceptual function
}

func void displayUserInfo(string name, int age) {
    Console.WriteLine("User Information:");
    Console.WriteLine("Name: " + name);
    Console.WriteLine("Age: " + age);
    
    if (age >= 18) {
        Console.WriteLine("Status: Adult");
    } else {
        Console.WriteLine("Status: Minor");
    }
}

// Interactive program
func void runUserProgram() {
    string name = getUserName();
    int age = getUserAge();
    displayUserInfo(name, age);
}
```

## Error Handling in Functions

### Return Value Validation
```dream
func bool divide(int dividend, int divisor, int* result) {
    if (divisor == 0) {
        return false;  // Indicate error
    }
    *result = dividend / divisor;  // Note: Pointer syntax conceptual
    return true;      // Indicate success
}

// Alternative approach using exceptions
func float safeDivide(float a, float b) {
    if (b == 0.0) {
        throw "Division by zero error";
    }
    return a / b;
}
```

### Validation Functions
```dream
func bool isValidAge(int age) {
    return age >= 0 && age <= 150;
}

func bool isValidEmail(string email) {
    // Simplified email validation
    return email.length > 5 && email.contains("@");  // Conceptual
}

func string validateInput(string input) {
    if (input == "") {
        throw "Input cannot be empty";
    }
    return input;
}
```

## Best Practices

### Function Naming
```dream
// Use verb-noun or descriptive names
func int calculateSum(int a, int b) { /* ... */ }      // Good
func bool isPositive(int num) { /* ... */ }            // Good
func string formatCurrency(float amount) { /* ... */ }  // Good

func int calc(int a, int b) { /* ... */ }              // Poor - unclear
func bool check(int num) { /* ... */ }                 // Poor - vague
```

### Single Responsibility
```dream
// Good - single responsibility
func float calculateCircleArea(float radius) {
    return 3.14159 * radius * radius;
}

func void printCircleArea(float area) {
    Console.WriteLine("Area: " + area);
}

// Poor - multiple responsibilities  
func void calculateAndPrintArea(float radius) {
    float area = 3.14159 * radius * radius;
    Console.WriteLine("Area: " + area);
    // Harder to reuse and test
}
```

### Parameter Validation
```dream
func float calculatePercentage(int part, int whole) {
    if (whole == 0) {
        throw "Cannot calculate percentage: whole cannot be zero";
    }
    if (part < 0 || whole < 0) {
        throw "Cannot calculate percentage: values must be non-negative";
    }
    return ((float)part / whole) * 100.0;
}
```

### Return Early Pattern
```dream
func string processText(string input) {
    if (input == "") {
        return "";  // Early return for edge case
    }
    
    if (input.length == 1) {
        return input.toUpperCase();  // Early return for simple case
    }
    
    // Main processing logic
    string result = input.trim();
    result = result.toLowerCase();
    return result;
}
```

Functions are essential building blocks that promote code reuse, maintainability, and testing. They provide clear interfaces and encapsulation while supporting Dream's type safety features.
