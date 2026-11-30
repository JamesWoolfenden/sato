# Sprint board

14 finding(s): 0 uncontested, 4 ruled, 0 disputed and awaiting a ruling, 0 fixed awaiting verification, 10 verified, 0 reopened.

## [ba] Valid CloudFormation with a Parameter lacking Description crashes parse with a nil-pointer panic

- high/high - src/cf/parse.go:96 - BA-param-no-description
- State: verified

- **ba** (verified): Built the binary and ran parse on a template with String/Number/List<String> parameters with and without Default, an empty Description, and a '${Foo}' Description: exit 0, no panic, missing Description yields description = "", and '${' is still escaped to '$${'. The guard is on the real Parse -> ParseVariables path, and the new test would panic without it because its parameter has no Description. Separate pre-existing defect seen, not part of this fix: List<String> parameters emit an empty 'type =' (tofu fmt fails). - src/cf/parse.go:96
- **qa** (extend): Confirmed in code, and it is untested: the only Description/Parameters references in src/cf/parse_test.go are commented-out lines, so no test feeds a Parameter without Description. The fix needs a regression test with a Description-less parameter. - src/cf/parse.go:97
- **reliability** (extend): The nil dereference is a panic, not a returned error, and nothing recovers it. One optional field missing from one parameter kills the whole run with a stack trace, and any files already written are left as partial output. The fix should add the nil guard and consider a recover at the Parse boundary that converts panics into errors. - src/cf/parse.go:97

**Fix (fixed):** ParseVariables now only dereferences param.Description when it is non-nil, leaving an empty description otherwise; ParseVariables is called from Parse at src/cf/parse.go:64, so a Description-less parameter no longer panics. - src/cf/parse.go:97 (test src/cf/parse_test.go:477)

**Ruling: accept** - Priority 1. Line 96 dereferences param.Description unconditionally, and Description is optional in CloudFormation, so a valid template panics. Fix first: nil-guard (empty description when nil) plus a regression test with a Description-less parameter. A recover at the Parse boundary is optional hardening, not required for this fix.

## [ba] Failed parse/bisect exits 0, so scripts and the Docker/GitHub Action cannot detect failure

- medium/high - main.go:58 - BA-exit-code
- State: ruled

- **reliability** (support): Confirmed: the Parse error is logged at INFO and the Action returns nil, so app.Run succeeds and the log.Fatal on line 196 never fires. Unattended runs also get no error-level line to alert on, so the fix needs both a non-zero exit and Error level. - main.go:58

**Ruling: accept** - The finding stood and is now resolved: both the parse and bisect Actions log at Error and return err (ee0fbbc), and entrypoint.sh ends with exit $? (9d569c5). Duplicate of the accepted reliability exit-code threads; no further work beyond keeping the regression tests.

## [ba] README Docker example uses a nonexistent 'scan' command

- medium/high - main.go:48 - BA-docker-scan
- State: ruled


**Ruling: accept** - The finding stood; resolved by c364f91. The README Docker example now runs 'parse -f /cfn/template.yml -d /cfn/.sato', a real command. The remaining 'pike scan' at line 269 is a different tool.

## [ba] GitHub Action entrypoint only supports parse, passes an empty-string arg, and drops the exit code

- medium/medium - entrypoint.sh:16 - BA-action-entrypoint
- State: ruled

- **qa** (support): Verified: the script ends at line 17 with an export and no exit, so bash returns that assignment's status of 0 regardless of sato's result, and no test covers entrypoint.sh. Even after main.go is fixed, the Action would still report success. - entrypoint.sh:17
- **reliability** (extend): The script's last command is 'export', which always returns 0, so the script exits 0 whatever sato returned. The exit code is lost even after main.go is fixed to return errors. Replace the last line with 'exit $?', or capture the status first and then 'exit "$status"'. - entrypoint.sh:17

**Ruling: accept** - Exit-code drop and empty-string arg are resolved by 9d569c5: the script now ends with 'exit $?' after invoking sato parse directly. Supporting bisect from the Action is a product decision not taken here, so it is out of scope for this fix.

## [ba] --ai-fallback help says it needs ANTHROPIC_API_KEY but Vertex auth also works

- low/medium - main.go:39 - BA-ai-flag-help
- State: ruled


**Ruling: accept** - The finding stood; resolved by 3c656bb. The flag usage text now names ANTHROPIC_VERTEX_PROJECT_ID and CLOUD_ML_REGION as the Vertex alternative.

## [qa] ARM resource-name traversal fix has no ARM-level test

- medium/medium - src/arm/resources.go:96 - QA-arm-traversal
- State: verified

- **ba** (extend): Beyond the missing test, the requirement is unspecified: a slash-bearing ARM name now returns an error that aborts the whole ParseResources run (return nil, write failure), while other per-resource problems only warn and continue. The intended behaviour (skip and warn versus abort) needs deciding before a test can assert it. - src/arm/resources.go:103
- **qa** (verified): Mutated safepath.Join to stop rejecting separators: TestParseResources_unsafeNameAborts failed for all four names (restored). The Parse-level test stays green under that mutation because Parse sanitises names first, so it is only a confinement smoke test, but its comment says so honestly and the ParseResources test does pin the b6bc758 abort. - src/arm/traversal_test.go:112
- **reliability** (extend): Operationally, the same loop 'continue's with a warning on template errors but returns on a write failure. One slash-bearing or rejected name aborts the whole ARM run midway and leaves a partial set of .tf files, and main.go then logs it at INFO and exits 0. The test should pin whether a rejected name skips that resource or fails the run, and the exit code that follows. - src/arm/resources.go:101

**Fix (fixed):** Added src/arm/traversal_test.go: TestParseResources_unsafeNameAborts pins that ParseResources (src/arm/resources.go:96, tfgen.Write) returns a non-nil *satoerrors.UnsafePathError for names ../x, ../../x, sub/x and a backslash variant, and writes nothing outside the destination (dest is a subdir of t.TempDir(); parent walked). TestParse_resourceNameStaysInDestination drives the real arm.Parse entry point; Parse's preprocess sanitises names so the unsafe name never reaches the writer there, and the test asserts nothing lands outside dest. Production unchanged. Proved to fail: bypassing safepath.Join in src/tfgen/write.go made the abort test fail (error not UnsafePathError; ../../escaped returned nil), then restored. - src/arm/resources.go:101 (test src/arm/traversal_test.go:91)

**Ruling: accept** - Confirmed: a rejected name surfaces from tfgen.Write at line 98 as a returned error that aborts ParseResources, while template errors only warn and continue. Decision: keep the current abort behaviour, since a traversal attempt in a template is hostile or corrupt input and should fail the run (non-zero exit now that bisect returns errors) rather than be silently skipped. The test should pin that ParseResources returns a non-nil error for a slash-bearing name and writes nothing outside destination.

## [qa] safepath test assertion cannot fail for the empty name

- low/high - src/safepath/safepath_test.go:31 - QA-weak-assert
- State: verified

- **qa** (verified): Mutated Join to return a non-UnsafePathError for the empty name: TestJoin failed with 'Join("") = x, want UnsafePathError' (restored), so the assertion can now fail for that case. - src/safepath/safepath_test.go:31

**Fix (fixed):** Dropped the '&& name != ""' clause from the error check at src/safepath/safepath_test.go:31, which by operator precedence skipped errors.As for the empty name; every rejected name now must yield *UnsafePathError. Proved by temporarily making Join("") return a FilepathError: the test failed, then the source was reverted. - src/safepath/safepath_test.go:31 (test src/safepath/safepath_test.go:31)

**Ruling: accept** - Confirmed: the condition 'err == nil || !errors.As(err, &unsafe) && name != ""' by precedence means an empty name only fails when err is nil, so a wrong error type for "" passes. Cheap fix: assert errors.As unconditionally for every name, adjusting Join if it returns a different error for empty input.

## [qa] promote.OpenPR (git push and gh pr create) has 0% coverage

- low/high - src/promote/promote.go:160 - QA-untested-openpr
- State: verified

- **qa** (verified): Diff of promote.go against db7c956^ shows only the loop body moved into the runStep var, with identical exec.Command/Dir/Stdout/Stderr and error wrapping. Dropping -u from git push and removing the error wrap each failed the tests (restored); the tests are not parallel so the package var is safe, and promote coverage is 74%. - src/promote/openpr_test.go:25

**Fix (fixed):** Extracted the per-command exec into a package-level seam runStep (default behaviour identical: exec.Command, Dir, stdout/stderr to os); OpenPR's loop calls it at src/promote/promote.go:185. New tests swap it and assert the exact 5-command sequence/args/dir and that a failure at each step stops the sequence with the step named and cause wrapped. OpenPR does no input validation, so none tested. Coverage 63.3% -> 74.0%. - src/promote/promote.go:185 (test src/promote/openpr_test.go:69)

**Ruling: accept** - OpenPR shells out to git and gh in a fixed step list with no injection seam, so it is untested. Worth fixing narrowly: make the command runner injectable (a package-level func var) and test step order and that a failing step stops the sequence, without real network or git calls.

## [qa] Claude.Convert and the cf WithAIFallback option are never exercised end to end

- low/medium - src/ai/claude.go:84 - QA-untested-ai-convert
- State: verified

- **qa** (verified): Mutated Claude.Convert (error wrap, text-block filter, model) and removed ai.Header in the cf and arm fallback paths: each broke a named test (restored). Run with -count=3 -shuffle=on: ai 97%, cf 84.7%, arm 73.2%, all green. Error-path tests pin warn-and-return-nil behaviour. - src/cf/fallback_e2e_test.go:50

**Fix (fixed):** Added tests only. Claude.Convert (src/ai/claude.go:100) is now driven against an httptest server via ANTHROPIC_BASE_URL (the SDK reads it itself, no production change): success parse, 400 error wrapped, and missing-marker response. cf.Parse and arm.ParseResources are driven with a fake ai.Converter on the success path (file content, AI header, draft, request fields) and the error path (pinned: converter error is warned, Parse returns nil, nothing written). Convert coverage 52.9% -> 100%. cancel paths not duplicated. - src/ai/claude.go:100 (test src/ai/claude_convert_test.go:44)

**Ruling: accept** - Convert takes a ctx and is behind the ai.Converter interface, so a fake converter can drive cf.Parse with WithAIFallback for an unmapped type and assert the generated file and error handling. Test Claude.Convert itself only if an httptest base URL is practical; otherwise the fake-converter test through cf and arm is sufficient.

## [qa] TestWrite writes test.tf into the package directory and passes with no output check

- low/high - src/tfgen/write_test.go:24 - QA-weak-write-test
- State: verified

- **qa** (verified): Appending a byte to the written output and making Write a no-op both failed TestWrite (restored), so the content check bites. Running the tfgen tests leaves git status unchanged (only .reviews/ untracked), since the output goes to t.TempDir(). - src/tfgen/write_test.go:42

**Fix (fixed):** TestWrite now writes into t.TempDir() (src/tfgen/write_test.go:31) instead of the package directory and reads the file back, asserting contents equal the input; mutating Write to append "X" made it fail. - src/tfgen/write_test.go:31 (test src/tfgen/write_test.go:43)

**Ruling: accept** - Confirmed: the only case writes to location "." and checks only the error, leaving test.tf in src/tfgen. Use t.TempDir() for the location and assert the file exists with the expected contents.

## [reliability] cf parse failures are logged at info level and the command exits 0

- high/high - main.go:58 - REL-exit-code
- State: verified

- **ba** (extend): Confirmed in code; the README also never states exit-code semantics, so the intended contract for CI use is unspecified. Fixing it is a behaviour change that should be documented (non-zero on any parse/write failure), and the per-resource skip-and-continue cases (Warn) need an explicit rule on whether they count as failure. - main.go:58
- **qa** (extend): There is no main_test.go and tests/integration never asserts on exit status, so this behaviour is entirely unproven; the fix needs a CLI-level test (run the app with a missing file and assert a non-zero result) or it will regress. file/destination are shared closure variables across parse and bisect, which makes in-process tests order-dependent. - main.go:58
- **reliability** (verified): Built the binary to a temp dir and ran parse: missing file, invalid YAML, a directory as the file, and -d under a regular file all exit 1 with an error-level line and the FTL 'Sato failure'. examples/template.yaml still exits 0. The returned err reaches log.Fatal at the bottom of main(). TestParseFailureExitsNonZero would fail if the return were reverted to nil, since it runs the real binary and asserts non-zero. It does not cover the unwritable-destination case. - main.go:66

**Fix (fixed):** The parse command Action now logs the cf.Parse error at Error level and returns it, so app.Run fails and the log.Fatal at main.go:~199 exits non-zero; main.go:56-61 is the Action of the 'parse' CLI command run from main(). Per-resource Warn-and-continue inside cf.Parse is unchanged and still exits 0. - main.go:66 (test main_test.go:42)

**Ruling: accept** - Priority 2. The parse Action logs the error at Info and returns nil, so app.Run succeeds and the log.Fatal at line 196 never fires; CI, Docker and the GitHub Action cannot see failure. Fix: return the error (and log at Error); document non-zero on parse/write failure. Per-resource Warn-and-continue stays non-fatal.

## [reliability] bisect (arm) command also swallows Parse errors and exits 0

- high/high - main.go:104 - REL-exit-code
- State: verified

- **reliability** (verified): Ran bisect with a missing file, malformed JSON, and a directory as the file: each exits 1 with error and FTL lines. examples/arm/smallest.json exits 0 and examples/arm/microsoft.compute/vm-simple-windows/azuredeploy.json with -d under a regular file exits 1 on the write failure. TestBisectFailureExitsNonZero would fail on revert. Extend note: smallest.json has an empty resources array, so the unwritable-destination case isn't exercised by the test fixture. Also, 'see' and 'promote' already return errors correctly, so I found no other return-nil-after-error paths in main.go. - main.go:116

**Fix (fixed):** The bisect command Action now logs the arm.Parse error at Error level and returns it instead of returning nil, so app.Run fails and the log.Fatal at the bottom of main() (main.go:~203) exits non-zero; main.go:98-110 is the Action of the 'bisect' CLI command run from main(). Regression test failed before (both cases exited 0) and passes after. - main.go:116 (test main_test.go:78)

**Ruling: accept** - Priority 2, same fix as the parse command and best done in the same change. The bisect Action logs arm.Parse errors at Info and returns nil at line 107, so failures exit 0. Return the error instead.

## [reliability] Vertex init panics on missing region/credentials and binds credentials to a per-call 60s context

- medium/medium - src/ai/claude.go:75 - REL-vertex-init
- State: verified

- **ba** (support): The README tells users to set ANTHROPIC_VERTEX_PROJECT_ID plus CLOUD_ML_REGION for Vertex, so a missing region is a plausible user error. The documented contract is a lazy client with a 60s per-call timeout, and a user would expect a clear error rather than a panic when the fallback fires. - README.md:211
- **reliability** (verified): Built the binary and ran parse --ai-fallback with project set and region empty, and with region set and GOOGLE_APPLICATION_CREDENTIALS pointing at a missing file: both now give a clear warning (the second via recover) instead of a panic, and the cached initErr is returned on every later resource. Credentials bind to context.Background(), the 60s WithTimeout still wraps Messages.New, and the API-key path is unchanged. The recover only wraps WithGoogleAuth, so it masks nothing else. I could not run go test -race because cgo is unavailable here; sync.Once publishes initErr and client safely, and ./src/ai tests pass without it. - src/ai/claude.go:81

**Fix (fixed):** Claude.init now returns an error for a missing CLOUD_ML_REGION, recovers vertex.WithGoogleAuth's credential panic into an error, and binds the credentials to context.Background() instead of the per-call timeout ctx; Convert (src/ai/claude.go:104, called from the converter path) surfaces the cached init error. API-key path unchanged. Test failed (panic) before, passes after. - src/ai/claude.go:89 (test src/ai/claude_test.go:116)

**Ruling: accept** - The finding stood; resolved by 346fca5. init now returns an error for an empty region and recovers panics from vertex auth setup into an error, and credentials use context.Background() rather than the per-call context.

## [reliability] AI fallback ignores caller cancellation: Background context, no signal handling, one sequential 60s call per resource

- low/medium - src/cf/lookup.go:94 - REL-ctx-cancel
- State: verified

- **qa** (extend): Hard-coding context.Background() means no test can prove cancellation or timeout behaviour today; threading a ctx is testable with a fake converter blocking on ctx.Done, but it changes the Parse signature and so touches every existing cf test caller. - src/cf/lookup.go:94
- **reliability** (not-fixed): Partial fix. The ctx reaches both fallback call sites (cf lookup.go and arm resources.go), no context.Background() remains in the fallback path, and an in-flight call is cancelled (the test proves it). But after cancellation the loop does not stop: the error is only logged at Warn and the loop continues to the next resource, calling the converter with the already-cancelled ctx. Parse then returns nil, so the process exits 0 with partial output; N remaining resources produce N immediate warnings. I confirmed the same behaviour with a built binary where every fallback fails (2 resources gave 2 warnings and a nil return). The test only checks that Parse returns. The fix needs a ctx.Err() check before each fallback call or after a failure, returning the error so main exits non-zero. The defer stop() is harmless here because log.Fatal skips it, and the process exits anyway. - src/cf/lookup.go:54
- **reliability** (verified): Traced the chain: the check returns a wrapped ctx error, cf.Parse wraps it in parseResourcesError and arm.Parse returns it, main.go logs it at Error and returns it to log.Fatal, so exit is non-zero. I did not run a real Ctrl-C without an AI backend. The per-call 60s timeout in Claude.Convert is on a derived ctx, so a slow resource leaves the caller ctx.Err() nil and still warns and continues. The check runs after any failed fallback, so a converter that ignores ctx is still caught. A converter that succeeds after cancellation lets the next fallback fail and trip the check. Cancellation during non-AI work does not matter because nothing blocks there. Remaining resources then finish without fallback, and a cancel after the last fallback gives a complete exit 0. Ordinary-error e2e tests, go test -shuffle=on for cf, arm and ai, and go vet all pass. With the check mutated away, TestParse_cancelStopsRemainingResources and TestParseResources_cancelStopsRemainingResources fail. Restored, and git status shows only .reviews/. - src/cf/lookup.go:54

**Fix (fixed):** After an aiFallback failure, if the context is cancelled/expired the loop now stops and returns a wrapped ctx error (errors.Is Canceled holds) instead of calling the converter for every remaining resource and exiting 0. Reached from main via cf.Parse (src/cf/parse.go:70) -> parseResources src/cf/lookup.go:57 and arm.Parse (src/arm/parse.go:64) -> ParseResources src/arm/resources.go:77. Ordinary converter errors still warn and continue. Partial files left in place. - src/cf/lookup.go:57 (test src/cf/cancel_stop_test.go:43)

**Ruling: accept** - Confirmed: lookup.go:94 hard-codes context.Background(), so Ctrl-C cannot cancel in-flight calls. Adopt the orchestrator's plan: a cf.WithContext functional option (and arm equivalent) with main.go using signal.NotifyContext, leaving Parse's signature intact; test with a fake converter blocking on ctx.Done. Parallelising the per-resource calls is out of scope.
