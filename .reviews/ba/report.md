# Ba review

5 finding(s).

### 1. Valid CloudFormation with a Parameter lacking Description crashes parse with a nil-pointer panic

- Severity: high
- Confidence: high
- BA-param-no-description
- Location: src/cf/parse.go:96

```go
myVariable.Description = strings.ReplaceAll(*param.Description
```

Claim: README.md:86

> Get yourself some valid CloudFormation*

Data flow:
1. Description is optional in CloudFormation Parameters
2. src/cf/parse.go:96 dereferences *param.Description unconditionally
3. Reproduced: template with Parameters.Env {Type: String} and no Description gives 'panic: runtime error: invalid memory address' at parse.go:96 (binary built from clean working tree)

Fix: Guard the nil pointer and use an empty description when absent.

### 2. GitHub Action entrypoint only supports parse, passes an empty-string arg, and drops the exit code

- Severity: medium
- Confidence: medium
- BA-action-entrypoint
- Location: entrypoint.sh:16

```
parse -f "$INPUT_FILE" "$flags"
```

Data flow:
1. entrypoint.sh:11 flags is empty and is quoted at line 16, so sato receives an empty positional argument
2. Only parse is reachable in Actions mode: no bisect, destination or --ai-fallback input
3. entrypoint.sh:17 stores the status in an exported var but never exits with it (and main.go returns 0 on errors anyway)
4. No documentation of Action inputs exists in the README

Fix: Drop the quoted empty arg, add inputs for command/destination/ai-fallback, and exit with the status. Document it.

### 3. README Docker example uses a nonexistent 'scan' command

- Severity: medium
- Confidence: high
- BA-docker-scan
- Location: main.go:48

```go
Name:  "parse",
```

Claim: README.md:77

> jameswoolfenden/sato scan -d /tf

Data flow:
1. Commands defined in main.go are parse, version, bisect, see, promote; no 'scan'
2. 'scan -d' looks copied from a sibling tool; it also passes a directory instead of a CFN file via -f
3. A Docker user following the README gets an unknown-command error

Fix: Change to: docker run --volume $PWD:/work -w /work jameswoolfenden/sato parse -f template.yml (and add the bisect form).

### 4. Failed parse/bisect exits 0, so scripts and the Docker/GitHub Action cannot detect failure

- Severity: medium
- Confidence: high
- BA-exit-code
- Location: main.go:58

```go
log.Info().Msgf("%v", err.Error())
```

Data flow:
1. main.go:56-61 logs the Parse error at INFO and returns nil
2. Reproduced: 'sato parse -f nope.yaml' prints an INF line and exits 0; an unparseable template likewise exits 0
3. bisect has the same pattern at main.go:102-107
4. entrypoint.sh users get green builds with no output

Fix: Return the error (cli.Exit with non-zero code) from the Action and log at error level.

### 5. --ai-fallback help says it needs ANTHROPIC_API_KEY but Vertex auth also works

- Severity: low
- Confidence: medium
- BA-ai-flag-help
- Location: main.go:39

```go
needs ANTHROPIC_API_KEY
```

Claim: README.md:210

> Auth: set 'ANTHROPIC_API_KEY' for the direct Anthropic API, or

Data flow:
1. README documents Vertex via ANTHROPIC_VERTEX_PROJECT_ID + CLOUD_ML_REGION; src/ai/claude.go:72 selects Vertex when the project var is set
2. The -help text only mentions the API key; precedence when both are set is undocumented
3. Nowhere is it stated that template content is sent to a third party

Fix: Update the flag help to mention both auth modes and precedence, and note that template content is sent to the model provider.

## Coverage

git status --short and git diff --stat were clean at start. Read README, main.go flags, entrypoint.sh, Dockerfile, cf/parse.go, ai config. Reproduced the panic and exit-code behaviour with a binary built from the working tree. Did not review per-resource template correctness, ARM parity with CFN (README admits ARM is incomplete), or the promote --pr flow beyond its documentation. Residual: README ToC omits AI fallback/Promote sections; unknown resource types without --ai-fallback only produce a warning with no summary of skipped resources.
