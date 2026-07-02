# riskcfg

![banner](documentation/banner.png)

riskcfg is a CLI utility for analyzing web application configuration files and detecting potentially unsafe settings.

The project is designed for static analysis of YAML and JSON configuration files. 
It detects risky options such as enabled debug mode, weak secrets or disabled authentication.

## Features
- YAML and JSON configuration analysis;
- detection of potentially unsafe settings;
- reading configuration from a file;
- stdin support;
- http server support;
- gRPC server support.

## Example Issue

The following configuration contains several unsafe settings:

``` yaml
app: 
    env: production 
    debug: true 

database: 
    user: postgres 
    password: postgres 
    sslmode: disable 
```

riskcfg detect the following problems:
```
HIGH: (database/sslmode) TLS is disabled by default. Enable TLS. [TLS_DISABLE]
LOW: (app/debug) Debug mode enabled. Disable debug mode in production configuration. [DEBUG_ENABLED]
MEDIUM: (database/password) Password is open and can be seen by everyone. Use methods of shielding or export keys into Vaults. [OPEN_PASSWORD]
ERROR: found 3 problem(s).
```

## Getting started

Clone the repository:

``` bash
git clone https://github.com/Mimist-Illusionard/riskcfg.git
cd riskcfg
```

Install dependencies:
``` go
go mod tidy
```

Build the application:

``` go
go build -o riskcfg ./cmd/riskcfg
```

After that, you can run the tool:
``` bash
./riskcfg ./examples/example.yaml
```

## Usage
### Analyze a YAML or JSON file
riskcfg ./path_to_file/file.yaml(.json)

### Read configuration from stdin
``` bash
./riskcfg --stdin
```

## Silent Mode
By default, if riskcfg finds issues, it exits with an error. 
This is useful for CI/CD pipelines, because the pipeline can fail when unsafe configuration is detected.

If you only want to print the issues without returning an error, use the --silent or -s flag:

``` bash
./riskcfg -s ./examples/config.unsafe.yaml
```

## Available Flags

| Flag          | Description                                              |
|---------------|----------------------------------------------------------|
| -s, --silent  | Do not exit with an error if issues are found            |
| --stdin       | Read configuration from standard input instead of a file |
| --http <port> | Start utility as HTTP server                             |
| --grpc <port> | Start utility as gRPC server                             |

## Supported Formats

Currently supported formats:
- YAML: .yaml, .yml;
- JSON: .json.

## Roadmap

riskcfg supports CLI, HTTP and gRPC interaction. 
The next step is to implement an http or gRPC server with an expanded pool of rules.

Recursive analyze directory with several configs and access check rights by os.Stat.