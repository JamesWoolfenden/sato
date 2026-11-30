# Qa review

5 finding(s).

### 1. ARM resource-name traversal fix has no ARM-level test

- Severity: medium
- Confidence: medium
- QA-arm-traversal
- Location: src/arm/resources.go:96

```go
err = tfgen.Write(output.String(), destination, *first+"."+strings.Replace(*name, "var.", "", 1))
```

Data flow:
1. Commit b6bc758 (GHSA-prgx-fhgv-v466) added traversal tests only in src/cf/traversal_test.go, src/tfgen/write_test.go, src/tfgen/helpers_test.go, src/ai/draft_test.go and src/safepath/safepath_test.go.
2. The ARM path takes the file name from myType["resource"] (src/arm/resources.go:63), which comes from an untrusted ARM template.
3. Searched src/arm/*_test.go for '../' style names and UnsafePathError: only relative example paths in parse_test.go match, no hostile or slash-bearing resource name.
4. safepath.Join rejects '/', so an ARM name containing a slash would now abort ParseResources with 'write failure'. Nothing tests whether that is intended.

Fix: Add an arm test that feeds ParseResources a resource whose name is '../../evil' and one whose name contains '/', asserting the file is not written outside destination and the behaviour on slash names is deliberate.

### 2. Claude.Convert and the cf WithAIFallback option are never exercised end to end

- Severity: low
- Confidence: medium
- QA-untested-ai-convert
- Location: src/ai/claude.go:84

```go
func (c *Claude) Convert(ctx context.Context, req Request) (*Result, error) {
```

Data flow:
1. Coverage profile shows Convert 0.0% and cf/options.go WithAIFallback 0.0%.
2. Searched src/cf/*_test.go for WithAIFallback: no match; the ARM side has fallback_test.go using WithAIFallback, cf does not.
3. Only parseResponse and buildPrompt are unit tested in claude_test.go, so the API call, error handling and context use are unproven.

Fix: Test Convert against an httptest server or an injected client, and add a cf Parse test using WithAIFallback with a stub converter.

### 3. promote.OpenPR (git push and gh pr create) has 0% coverage

- Severity: low
- Confidence: high
- QA-untested-openpr
- Location: src/promote/promote.go:160

```go
func OpenPR(root, sourceType, tfType string) error {
```

Data flow:
1. go test ./src/... -coverprofile shows promote.go OpenPR 0.0%; package total 63.3%.
2. Searched src/promote/promote_test.go for OpenPR: only TestRun_cf and Test_camel exist; no test for the azurerm target branch, for updateSee, or for the 'already exists' error path either.

Fix: Test OpenPR with a fake git/gh on PATH or by making the command runner injectable; add a Run test for the azurerm target and for an existing dest.

### 4. safepath test assertion cannot fail for the empty name

- Severity: low
- Confidence: high
- QA-weak-assert
- Location: src/safepath/safepath_test.go:31

```go
if err == nil || !errors.As(err, &unsafe) && name != "" {
```

Data flow:
1. Precedence is err==nil || (!As && name!=""). For name=="" any non-nil error passes, so the error type is never checked for the empty-name case.
2. The same loop line 27 includes "" in the list of must-be-UnsafePathError names.

Fix: Drop the name != "" clause and require errors.As to succeed for every rejected name.

### 5. TestWrite writes test.tf into the package directory and passes with no output check

- Severity: low
- Confidence: high
- QA-weak-write-test
- Location: src/tfgen/write_test.go:24

```go
{"Pass", args{"gibberine", ".", "test"}, false},
```

Data flow:
1. Location '.' is the source directory; src/tfgen/test.tf now exists and is hidden only by .gitignore:28 (src/tfgen/*.tf).
2. The test only checks err != nil; it never reads the file back, and it runs 'tofu fmt' on a real binary if present, so behaviour depends on the machine.

Fix: Use t.TempDir() as location and assert the file content.

## Coverage

git status at start: only untracked .reviews/ plus many modified/new schema/*.json files (pre-existing, not touched by me); source files clean. go test ./... -cover all pass: ai 64.3%, arm 72.6%, cf 82.5%, promote 63.3%, safepath 84.6%, satoerrors 76.5%, see 88.9%, tfgen 79.6%; main.go, see/gen, tests/utils 0%; integration tests took 55s. Regression check: b6bc758 traversal fix is well covered for cf, tfgen, ai and safepath, but not for ARM. Not covered: main.go CLI flag wiring, see/gen. Residual risk: ARM name handling, promote, AI client.
