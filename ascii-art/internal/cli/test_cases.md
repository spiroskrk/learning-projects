# CLI Test Cases

## Interactive Mode

| Input sequence          | Expected                              |
| ----------------------- | ------------------------------------- |
| `""`                    | retry text prompt                     |
| `"   "`                 | accepted as text                      |
| `/exit`                 | `exit=true`                           |
| `hello` + `1`           | text=`hello`, standard path           |
| `hello` + `2`           | text=`hello`, shadow path             |
| `hello` + `3`           | text=`hello`, thinkertoy path         |
| `hello` + `9` + `2`     | retry banner only, then shadow path   |
| `hello` + `abc` + `1`   | retry banner only, then standard path |
| `hello` + `""` + `3`    | retry banner only, then thinkertoy    |
| `hello` + `/exit`       | `exit=true` at banner prompt          |
| `""` + `hello` + `1`    | retry text prompt, then standard path |
| `Hello\nThere` + `1`    | escaped newline text is preserved     |
| `hello` + ` 2 `         | trims banner choice whitespace        |
| EOF before text         | returns an error and `exit=true`      |
| EOF before banner       | returns an error and `exit=true`      |

## Argument Mode

| Args                                    | Expected                    |
| --------------------------------------- | --------------------------- |
| `["ascii-art"]`                         | missing text error          |
| `["ascii-art", "hello"]`                | standard path               |
| `["ascii-art", "hello", "standard"]`   | standard path               |
| `["ascii-art", "hello", "standard.txt"]` | standard path             |
| `["ascii-art", "hello", "shadow"]`     | shadow path                 |
| `["ascii-art", "hello", "shadow.txt"]` | shadow path                 |
| `["ascii-art", "hello", "thinkertoy"]` | thinkertoy path             |
| `["ascii-art", "hello", "thinkertoy.txt"]` | thinkertoy path       |
| `["ascii-art", ""]`                    | empty text error            |
| `["ascii-art", "hello", "unknown"]`    | invalid banner error        |
| `["ascii-art", "hello", "1"]`          | invalid banner error        |
| `["ascii-art", "hello", "standard", "extra"]` | too many args error |

## Mode Picker

| Args                         | Expected                                  |
| ---------------------------- | ----------------------------------------- |
| `["ascii-art", "hello"]`     | argument mode with standard path          |
| `["ascii-art", "hello", "shadow"]` | argument mode with shadow path      |
| `["ascii-art"]` with `/exit` | interactive mode exits with `exit=true`   |
