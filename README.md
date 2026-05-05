# mkstruct
 
Scaffold a project directory tree from a Markdown schema.
 
## Install
 
```bash
go install github.com/Zaki-goumri/mkstruct
```
 
Or build from source:
 
```bash
git clone https://github.com/Zaki-goumri/mkstruct
cd mkstruct
```
 
### Flags
 
| Flag | Default | Description |
|------|---------|-------------|
| `-root` | `.` | Output root directory |
| `-dry-run` | `false` | Print what would be created without touching disk |
| `-v` | `false` | Verbose — show every file and dir as it is created |
 
## Examples
 
Scaffold into current directory:
```bash
mkstruct schema.md
```
 
Scaffold into a specific directory:
```bash
mkstruct -root ~/projects schema.md
```
 
Preview without creating anything:
```bash
mkstruct -dry-run schema.md
```
 
Pipe from stdin:
```bash
cat README.md | mkstruct -root /tmp/preview
```
 
## Schema Format
 
Write your project tree inside a fenced code block in any `.md` file. Directories end with `/`, inline `#` comments are ignored.
 
~~~markdown
```
myapp/
├── cmd/
│   └── main.go
├── internal/
│   ├── server/
│   │   └── handler.go    # HTTP handlers
│   └── config/
│       └── config.go
├── go.mod
└── README.md
```
~~~
 
You can also paste the tree directly without a code fence mkstruct will detect it automatically.
 
## How It Works
 
Each line's depth is determined by the rune index of the branch character (`├` or `└`) divided by 4, since each indent level is exactly 4 characters wide (`│   ` or `    `). A depth-keyed stack tracks the current path — directories are pushed onto the stack, files are not.
 
