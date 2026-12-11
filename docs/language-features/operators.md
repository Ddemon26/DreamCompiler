# Operators

Dream provides a comprehensive set of operators for manipulating data, performing calculations, and controlling program logic. This section covers all operators organized by category and usage patterns.

## Overview

Operators in Dream are symbols or keywords that perform operations on operands (variables, literals, or expressions). They are categorized by:

- **Functionality** - What they do (arithmetic, logical, etc.)
- **Precedence** - Order of evaluation in expressions
- **Associativity** - Left-to-right or right-to-left evaluation
- **Operand Count** - Unary, binary, or ternary

## Operator Categories

### 🔢 Arithmetic & String Operators
Perform mathematical calculations on numeric types and string concatenation.

| Operator | Name | Example | Result |
|----------|------|---------|--------|
| `+` | Addition | `5 + 3` | `8` |
| `+` | String Concatenation | `"Hello" + " World"` | `"Hello World"` |
| `+` | Mixed Concatenation | `"Count: " + 42` | `"Count: 42"` |
| `-` | Subtraction | `5 - 3` | `2` |
| `*` | Multiplication | `5 * 3` | `15` |
| `/` | Division | `10 / 3` | `3` (integer), `3.333...` (float) |
| `%` | Modulo | `10 % 3` | `1` |
| `-` | Unary Minus | `-5` | `-5` |
| `+` | Unary Plus | `+5` | `5` |

#### Numeric Operations
```dream
int a = 10, b = 3;
int sum = a + b;        // 13
int difference = a - b; // 7
int product = a * b;    // 30
int quotient = a / b;   // 3 (integer division)
int remainder = a % b;  // 1

float x = 10.0, y = 3.0;
float result = x / y;   // 3.333...
```

#### String Concatenation
The `+` operator provides powerful string concatenation with automatic type conversion:

```dream
// String + String
string greeting = "Hello" + " " + "World";  // "Hello World"

// String + Numbers
string message = "Count: " + 42;            // "Count: 42"
string price = "Cost: $" + 29.99;          // "Cost: $29.99"

// Mixed expressions
int items = 5;
float total = 99.50;
string summary = "Items: " + items + ", Total: $" + total;
// Result: "Items: 5, Total: $99.50"

// Array elements
string words[2];
words[0] = "Dream";
words[1] = words[0] + " Language";          // "Dream Language"
```

**📖 [Complete Arithmetic Guide](../reference/v1.1/arithmetic.md) | [String Operations](../reference/v1.1/strings.md)**

### 📊 Comparison Operators
Compare values and return boolean results.

| Operator | Name | Example | Description |
|----------|------|---------|-------------|
| `==` | Equal | `a == b` | True if values are equal |
| `!=` | Not Equal | `a != b` | True if values are different |
| `<` | Less Than | `a < b` | True if a is less than b |
| `<=` | Less Equal | `a <= b` | True if a is less than or equal to b |
| `>` | Greater Than | `a > b` | True if a is greater than b |
| `>=` | Greater Equal | `a >= b` | True if a is greater than or equal to b |

```dream
int score = 85;
bool passed = score >= 60;        // true
bool perfect = score == 100;      // false
bool needsImprovement = score < 70; // false

string name1 = "Alice";
string name2 = "Bob";
bool sameNames = name1 == name2;   // false
bool differentNames = name1 != name2; // true
```

**📖 [Complete Comparison Guide](../reference/v1.1/comparison.md)**

### 🔗 Logical Operators
Perform boolean logic operations.

| Operator | Name | Example | Description |
|----------|------|---------|-------------|
| `&&` | Logical AND | `a && b` | True if both operands are true |
| `\|\|` | Logical OR | `a \|\| b` | True if either operand is true |
| `!` | Logical NOT | `!a` | True if operand is false |

```dream
bool isAdult = age >= 18;
bool hasLicense = true;
bool canDrive = isAdult && hasLicense;  // Both must be true

bool isWeekend = day == "Saturday" || day == "Sunday";
bool isWorking = !isWeekend;  // Inverse of isWeekend

// Short-circuit evaluation
bool result = false && expensiveFunction();  // expensiveFunction() not called
```

**📖 [Complete Logical Guide](../reference/v1.1/logical.md)**

### ⚡ Bitwise Operators
Manipulate individual bits for low-level programming.

| Operator | Name | Example | Description |
|----------|------|---------|-------------|
| `&` | Bitwise AND | `a & b` | Sets bit if both bits are 1 |
| `\|` | Bitwise OR | `a \| b` | Sets bit if either bit is 1 |
| `^` | Bitwise XOR | `a ^ b` | Sets bit if bits are different |
| `~` | Bitwise NOT | `~a` | Inverts all bits |
| `<<` | Left Shift | `a << n` | Shifts bits left by n positions |
| `>>` | Right Shift | `a >> n` | Shifts bits right by n positions |

```dream
int a = 12;     // Binary: 1100
int b = 10;     // Binary: 1010

int andResult = a & b;   // Binary: 1000 = 8
int orResult = a | b;    // Binary: 1110 = 14
int xorResult = a ^ b;   // Binary: 0110 = 6
int notResult = ~a;      // Binary: 0011 = -13 (two's complement)

int shifted = a << 2;    // Binary: 110000 = 48 (multiply by 4)
int unshifted = a >> 1;  // Binary: 110 = 6 (divide by 2)
```

**📖 [Complete Bitwise Guide](../reference/v1.1/bitwise.md)**

### ❓ Conditional Operator
Provide inline conditional expressions (ternary operator).

```dream
// Syntax: condition ? valueIfTrue : valueIfFalse
int age = 20;
string status = age >= 18 ? "adult" : "minor";

float temperature = 25.5;
string weather = temperature > 30.0 ? "hot" : 
                 temperature > 20.0 ? "warm" : "cool";

int max = a > b ? a : b;  // Get maximum of two values
```

**📖 [Complete Conditional Guide](../reference/v1.1/conditional.md)**

## Assignment Operators

### Basic Assignment

```dream
int x = 10;         // Initialize
x = 20;             // Assign new value
```

### Compound Assignment
Combine operations with assignment for concise code.

| Operator | Equivalent | Example |
|----------|------------|---------|
| `+=` | `x = x + y` | `x += 5` |
| `-=` | `x = x - y` | `x -= 3` |
| `*=` | `x = x * y` | `x *= 2` |
| `/=` | `x = x / y` | `x /= 4` |
| `%=` | `x = x % y` | `x %= 3` |
| `&=` | `x = x & y` | `x &= mask` |
| `\|=` | `x = x \| y` | `x \|= flag` |
| `^=` | `x = x ^ y` | `x ^= toggle` |
| `<<=` | `x = x << y` | `x <<= 2` |
| `>>=` | `x = x >> y` | `x >>= 1` |

```dream
int score = 100;
score += 50;    // score is now 150
score -= 25;    // score is now 125
score *= 2;     // score is now 250
score /= 5;     // score is now 50

// Bitwise compound assignment
int flags = 0b00001010;
flags |= 0b00000101;   // Set additional bits
flags &= 0b11110000;   // Clear lower 4 bits
flags ^= 0b11111111;   // Toggle all bits
```

Owned mutable scalar string identifiers also support `+=` with a string or null
operand. It evaluates the operand once, concatenates before releasing the old
storage, and yields the new string. Null contributes empty text; a declaration
initialized by the result receives an independent copy. Const updates and numeric,
bool or char operands are rejected. Numeric `+=` keeps its existing behavior.
In `view(text += fourth());`, the append releases the eligible final join from
up to four returned appends before the proven Console wrapper runs. See the
[wrapper append rule](../development/string-ownership.md#console-wrapper-append-arguments-with-four-returned-appends-p0103).
In `view(text += joinedTwice(source));`, the append releases a proven second
join over a borrowed identity call before a qualifying wrapper for either
Console writer runs. See the
[second-join wrapper append rule](../development/string-ownership.md#console-wrapper-append-arguments-with-a-second-join-from-an-identity-call-p0134).
A complete `text += fourth();` statement can release a factory's original
join from up to four proven returned appends. The append reads the current
destination after the factory call and releases the operand after installing
the concatenation. See the
[append statement rule](../development/string-ownership.md#complete-append-statements-with-four-returned-appends-p0100).
A complete `text += joinedTwice(source);` statement also releases a proven
second join over a borrowed identity call. The updated target and the caller's
source remain readable after the append. See the
[second-join append rule](../development/string-ownership.md#complete-appends-with-a-second-join-from-an-identity-call-p0131).
A complete `text += joinedThrice(source);` statement does the same for a
proven third join. See the
[third-join append rule](../development/string-ownership.md#complete-appends-with-a-third-join-from-an-identity-call-p0141).
A direct scalar initializer such as `string snapshot = (text += fourth());`
also releases the original join from up to four proven returned appends.
The snapshot owns a copy of the new destination value. See the
[initializer rule](../development/string-ownership.md#append-initializers-with-four-returned-appends-p0101).
The same ownership applies to `string snapshot = (text += joinedTwice(source));`
when the factory returns a proven second join over a borrowed identity call.
See the
[second-join initializer rule](../development/string-ownership.md#snapshot-initializers-with-a-second-join-from-an-identity-call-p0132).
`string snapshot = (text += joinedThrice(source));` also releases a proven
third join before copying the installed value into independently owned storage.
See the [third-join initializer rule](../development/string-ownership.md#snapshot-initializers-with-a-third-join-from-an-identity-call-p0142).
`string snapshot = (text += joinedFourTimes(source));` also consumes a proven
fourth join. The append reads the target after evaluating the factory arguments,
and the snapshot owns a separate copy. See the
[fourth-join initializer rule](../development/string-ownership.md#snapshot-initializers-with-a-fourth-join-from-an-identity-call-p0152).
`Console.Write(text += fourth());` and `Console.WriteLine(text += fourth());`
release an eligible final join from up to four returned appends before
printing the updated destination. See the
[Console append rule](../development/string-ownership.md#console-output-of-appends-with-four-returned-appends-p0102).
Appending a proven second join over a borrowed identity call also releases the
join before printing in `Console.Write(text += joinedTwice(source));` and
`Console.WriteLine(text += joinedTwice(source));`.
See the [second-join Console append rule](../development/string-ownership.md#console-output-of-appends-with-a-second-join-from-an-identity-call-p0133).
In a complete statement such as `Console.WriteLine(text += joinedThrice(source));`,
the append releases a proven third join over a borrowed identity call before
either writer prints, and `text` keeps the printed value. See the
[third-join Console append rule](../development/string-ownership.md#console-output-of-appends-with-a-third-join-from-an-identity-call-p0143).
Either writer also releases a proven fourth join in a complete
`Console.Write(text += joinedFourTimes(source));` or
`Console.WriteLine(text += joinedFourTimes(source));` statement. It prints
the concatenation installed in `text` after the factory arguments run.
See the [fourth-join Console append rule](../development/string-ownership.md#console-output-of-appends-with-a-fourth-join-from-an-identity-call-p0153).

`view(text += joinedThrice(source));` releases the same kind of join before
calling a proven wrapper for either Console writer. The owned scalar `text`
keeps the installed value. See the
[third-join wrapper append rule](../development/string-ownership.md#console-wrapper-append-arguments-with-a-third-join-from-an-identity-call-p0144).
A proven wrapper also receives the concatenation from
`view(text += joinedFourTimes(source));` after the append releases the original
fourth join. See the
[fourth-join wrapper append rule](../development/string-ownership.md#console-wrapper-append-arguments-with-a-fourth-join-from-an-identity-call-p0154).

A direct `return (text += fourth());` can release the original join from up to
four proven returned appends and return the installed concatenation. See the
[direct append return rule](../development/string-ownership.md#direct-append-returns-with-four-returned-appends-p0104).
A direct `return (text += borrowed(prefix));` keeps the owned local backing the
operand live until the append finishes when `borrowed` only returns its sole
scalar string parameter. See the
[borrowed append return rule](../development/string-ownership.md#borrowed-local-operands-in-a-direct-append-return-p0106).
In `return (text += borrowed(source));`, `source` can also be an unchanged
scalar string parameter. A synchronous direct return outside exception regions
releases its other visible owned scalar string locals after concatenation. See
the [direct identity append rule](../development/string-ownership.md#direct-identity-append-of-a-borrowed-parameter-p0115).
See the [string ownership contract](../development/string-ownership.md) for
conditional operands and the limits on borrowed parameter, field, and index
destinations.

```dream
string text = "Hello";
string snapshot = (text += " World");
text += "!"; // snapshot remains "Hello World"
```

### Increment and Decrement

```dream
int counter = 5;

// Post-increment/decrement (returns old value, then modifies)
int a = counter++;  // a = 5, counter = 6
int b = counter--;  // b = 6, counter = 5

// Pre-increment/decrement (modifies first, then returns new value)
int c = ++counter;  // counter = 6, c = 6
int d = --counter;  // counter = 5, d = 5

// Common usage in loops
for (int i = 0; i < 10; i++) {    // Post-increment
    Console.WriteLine(i);
}

for (int j = 10; j > 0; --j) {    // Pre-decrement
    Console.WriteLine(j);
}
```

## Operator Precedence

Understanding precedence helps write correct expressions without excessive parentheses:

| Precedence | Operators | Associativity | Description |
|------------|-----------|---------------|-------------|
| 1 (Highest) | `()`, `[]`, `.` | Left-to-right | Grouping, indexing, member access |
| 2 | `!`, `~`, `-`, `+`, `++`, `--` | Right-to-left | Unary operators |
| 3 | `*`, `/`, `%` | Left-to-right | Multiplicative |
| 4 | `+`, `-` | Left-to-right | Additive |
| 5 | `<<`, `>>` | Left-to-right | Shift |
| 6 | `<`, `<=`, `>`, `>=` | Left-to-right | Relational |
| 7 | `==`, `!=` | Left-to-right | Equality |
| 8 | `&` | Left-to-right | Bitwise AND |
| 9 | `^` | Left-to-right | Bitwise XOR |
| 10 | `\|` | Left-to-right | Bitwise OR |
| 11 | `&&` | Left-to-right | Logical AND |
| 12 | `\|\|` | Left-to-right | Logical OR |
| 13 | `? :` | Right-to-left | Conditional |
| 14 (Lowest) | `=`, `+=`, `-=`, etc. | Right-to-left | Assignment |

### Precedence Examples

```dream
// Without parentheses - using precedence rules
int result = 2 + 3 * 4;         // 14 (not 20), multiplication first
bool test = 5 > 3 && 2 < 4;     // true, comparisons before logical AND
int value = 10 + 5 > 8 ? 1 : 0; // 1, addition before comparison before conditional

// With parentheses for clarity
int result2 = (2 + 3) * 4;      // 20, addition first
bool test2 = (5 > 3) && (2 < 4); // true, explicit grouping
int value2 = (10 + 5) > 8 ? 1 : 0; // 1, explicit grouping
```

## String Operations

Special operator behavior with strings:

```dream
// String concatenation with +
string first = "Hello";
string second = "World";
string combined = first + " " + second;  // "Hello World"

// Automatic type conversion in concatenation
int age = 25;
string message = "Age: " + age;  // "Age: 25"

float price = 19.99;
string priceTag = "Price: $" + price;  // "Price: $19.99"

// String comparison
string name1 = "Alice";
string name2 = "Alice";
bool same = name1 == name2;  // true

// String concatenation is left-associative
string result = "Value: " + 10 + 20;  // "Value: 1020" (not "Value: 30")
string result2 = "Value: " + (10 + 20); // "Value: 30" (parentheses force addition)
```

## Practical Examples

### Calculator Functions

```dream
// Using various operators in calculations
func float calculateTax(float amount, float rate) {
    return amount * (rate / 100.0);
}

func int roundToNearest(float value) {
    return (int)(value + 0.5);  // Simple rounding
}

func bool isEven(int number) {
    return (number & 1) == 0;   // Bitwise check for even numbers
}

func int clamp(int value, int min, int max) {
    return value < min ? min : (value > max ? max : value);
}
```

### Data Processing

```dream
// Working with flags using bitwise operators
int PERMISSION_READ = 0b001;    // 1
int PERMISSION_WRITE = 0b010;   // 2
int PERMISSION_EXECUTE = 0b100; // 4

func bool hasPermission(int userPerms, int checkPerm) {
    return (userPerms & checkPerm) != 0;
}

func int grantPermission(int userPerms, int newPerm) {
    return userPerms | newPerm;
}

func int revokePermission(int userPerms, int removePerm) {
    return userPerms & ~removePerm;
}

// Usage
int userPermissions = PERMISSION_READ | PERMISSION_WRITE;  // 3
bool canRead = hasPermission(userPermissions, PERMISSION_READ);    // true
bool canExecute = hasPermission(userPermissions, PERMISSION_EXECUTE); // false
userPermissions = grantPermission(userPermissions, PERMISSION_EXECUTE); // 7
```

### Conditional Logic

```dream
// Complex conditional expressions
func string determineGrade(int score) {
    return score >= 90 ? "A" :
           score >= 80 ? "B" :
           score >= 70 ? "C" :
           score >= 60 ? "D" : "F";
}

func bool isValidDate(int day, int month, int year) {
    return day >= 1 && day <= 31 &&
           month >= 1 && month <= 12 &&
           year >= 1900 && year <= 2100;
}

func int getMaxOfThree(int a, int b, int c) {
    return a > b ? (a > c ? a : c) : (b > c ? b : c);
}
```

## Best Practices

### 1. Use Parentheses for Clarity

```dream
// Good - clear intent with parentheses
bool isValidRange = (value >= min) && (value <= max);
int calculation = (a + b) * (c - d);

// Acceptable - simple expressions
int sum = a + b + c;
bool isPositive = value > 0;
```

### 2. Prefer Readable Over Clever

```dream
// Good - clear and readable
bool isWeekend = (day == "Saturday") || (day == "Sunday");

// Poor - unnecessarily complex
bool isWeekend = !!(day == "Saturday" | day == "Sunday");  // Don't do this
```

### 3. Use Appropriate Operators

```dream
// Good - use logical operators for booleans
bool result = isActive && isValid;

// Poor - using bitwise operators for booleans
bool result = isActive & isValid;  // Works but misleading

// Good - use bitwise operators for flags
int flags = FLAG_A | FLAG_B | FLAG_C;

// Poor - using logical operators for flags
bool flags = FLAG_A || FLAG_B || FLAG_C;  // Wrong type and logic
```

### 4. Be Careful with Floating-Point Comparisons

```dream
// Poor - direct floating-point comparison
float a = 0.1 + 0.2;
bool equal = (a == 0.3);  // May be false due to precision

// Good - use epsilon for floating-point comparison
func bool floatEquals(float a, float b, float epsilon) {
    float diff = a - b;
    return (diff < 0 ? -diff : diff) < epsilon;
}

bool equal = floatEquals(a, 0.3, 0.0001);
```

## Performance Tips

### 1. Use Appropriate Operations

```dream
// Fast - bitwise operations for powers of 2
int doubled = value << 1;        // Multiply by 2
int halved = value >> 1;         // Divide by 2 (positive numbers)
bool isEven = (value & 1) == 0;  // Check if even

// Fast - avoid expensive operations in loops
for (int i = 0; i < array.length; i++) {  // Cache length if not constant
    // Process array[i]
}
```

### 2. Leverage Short-Circuit Evaluation

```dream
// Efficient - cheap condition first
if (isEnabled && expensiveCheck()) {
    // expensiveCheck() only called if isEnabled is true
}

// Efficient - null check before member access
if (object != null && object.isValid()) {
    // Prevents null reference errors
}
```

## Next Steps

After mastering operators, explore these related topics:

1. **[Control Flow](language-guide/control-flow.md)** - Use operators in conditional statements and loops
2. **[Functions](functions-overview.md)** - Create functions that use operators effectively
3. **[Type System](../fundamentals/type-system.md)** - Understand how operators work with different types
4. **[Expression Grammar](../reference/grammar/Grammar.md)** - Build complex expressions using multiple operators

Operators are the building blocks for creating expressions and controlling program logic. Understanding their behavior, precedence, and appropriate usage is essential for writing effective Dream programs.
