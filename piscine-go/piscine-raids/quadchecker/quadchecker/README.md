Quad Suite: All-in-One Generator & Checker

This project is a polymorphic Go application that serves as a complete suite for the "Quad" series. Depending on the name of the executable or how it is called, the program functions as a Builder, a Quad Generator (A, B, C, D, or E), or a Quad Checker.
🛠 Features

    Self-Bootstrapping: Build all necessary binaries with a single command.

    Polymorphic Execution: One source file (main.go) handles multiple roles.

    Exact Pattern Matching: Recognizes dimensions and types of ASCII quads.

    Unicode Support: Correctly handles multi-byte characters using rune-length validation.

    Automatic Cleanup: Automatically removes go.mod after building to maintain a clean workspace.

🚀 How to Use
1. The Setup (Factory Mode)

First, initialize your module and run the program normally. This will build the six required binaries:
Bash

go mod init quadchecker
go run main.go

What happens: The program detects it is not being piped and has no arguments. It compiles itself six times into quadA, quadB, quadC, quadD, quadE, and quadchecker, then deletes the go.mod file.
2. Generating Quads (Generator Mode)

Once built, you can use any of the quad binaries to print shapes:
Bash

./quadA 5 3
./quadB 1 1

3. Identifying Quads (Checker Mode)

Pipe the output of any generator (including external ones) into the quadchecker:
Bash

./quadA 3 3 | ./quadchecker

Expected Output:
Plaintext

[quadA] [3] [3]

📐 Supported Patterns
Type	Description
quadA	Rounded corners with o, horizontal -, vertical |.
quadB	Slanted corners with / and \, edges with *.
quadC	Top corners A, bottom corners C, edges B.
quadD	Left corners A, right corners C, edges B.
quadE	Opposite corners (A/C), edges B.
⚠️ Error Handling

The program identifies "Not a quad function" if:

    Empty Input: The generator provided no output.

    Jagged Shapes: The input rectangle has uneven row lengths.

    Invalid Characters: The shapes use characters that do not match the A-E logic.

    No Data: The checker is run without piped input.

📂 Project Structure

After running the factory mode, your directory will look like this:
Plaintext

.
├── main.go         # The polymorphic source code
├── quadA           # Generator A
├── quadB           # Generator B
├── quadC           # Generator C
├── quadD           # Generator D
├── quadE           # Generator E
└── quadchecker     # The identification tool