# Reliability review

4 finding(s).

### 1. cf parse failures are logged at info level and the command exits 0

- Severity: high
- Confidence: high
- REL-exit-code
- Location: main.go:58

```go
log.Info().Msgf("%v", err.Error())
```

Data flow:
1. main.go:56 err := cf.Parse(file, destination, opts...)
2. main.go:58 error is only logged at Info
3. main.go:61 return nil, so app.Run succeeds and log.Fatal at main.go:196 is never reached; exit status is 0
4. CI scripts see success after a failed or partial conversion (parse errors from cf.Parse include write failures and template errors)

Fix: Return the error (wrapped) from the Action so main exits non-zero; log at Error level.

### 2. bisect (arm) command also swallows Parse errors and exits 0

- Severity: high
- Confidence: high
- REL-exit-code
- Location: main.go:104

```go
log.Info().Msgf("%v", err.Error())
```

Data flow:
1. main.go:102 err := arm.Parse(file, destination, opts...)
2. main.go:104 logged at Info only
3. main.go:107 return nil

Fix: Return the error from the Action instead of logging it and returning nil.

### 3. Vertex init panics on missing region/credentials and binds credentials to a per-call 60s context

- Severity: medium
- Confidence: medium
- REL-vertex-init
- Location: src/ai/claude.go:75

```go
opts = append(opts, vertex.WithGoogleAuth(ctx, region, project))
```

Data flow:
1. claude.go:85 ctx is context.WithTimeout(ctx, callTimeout) with defer cancel()
2. claude.go:88 c.once.Do(func() { c.init(ctx) }) passes that per-call ctx into WithGoogleAuth
3. vertex.WithGoogleAuth panics if CLOUD_ML_REGION is empty or ADC not found (SDK vertex.go:29-34), giving a stack trace instead of an error
4. the credentials/HTTP client built from the first call's ctx outlive it; once cancelled at return of the first Convert, later token refreshes can fail with context canceled for subsequent resources in the same run

Fix: Validate CLOUD_ML_REGION up front and return an error; build the Vertex client with a long-lived context (context.Background()) and recover/convert init failures to errors.

### 4. AI fallback ignores caller cancellation: Background context, no signal handling, one sequential 60s call per resource

- Severity: low
- Confidence: medium
- REL-ctx-cancel
- Location: src/cf/lookup.go:94

```go
res, err := conv.Convert(context.Background(), ai.Request{
```

Data flow:
1. lookup.go:94 uses context.Background(), so Ctrl-C/SIGTERM cannot interrupt an in-flight request
2. claude.go:85 caps each call at 60s but the SDK default retries add to this; with many unmapped resources processed serially a run can take very long
3. failures only log a Warn (lookup.go:54) and the run still exits 0 with missing resources

Fix: Thread a signal.NotifyContext context from main through Parse into Convert; count AI failures and return a non-zero exit at the end.

## Coverage

git status --short and git diff --stat were clean at start. Covered main.go, src/ai (claude.go, ai.go), the AI fallback call sites in cf and arm, and exit-code handling. No HTTP clients elsewhere (only the Anthropic SDK, which has its own default retries). Not reviewed in depth: template rendering in cf/arm resources, tfgen.Write, promote (gh shelling). Residual risk: partial output after mid-run failures is not cleaned up.
