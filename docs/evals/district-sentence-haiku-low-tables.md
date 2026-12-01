### The rule call

| Model | Effort | correct | first_attempt | Errors |
|---|---|---|---|---|
| `claude-haiku-5-5` | low | 48/51 | 45/45 | 0 |

| Model | Total, median | Total, p95 | Retried, left out | Input tokens | Output tokens | Of them thinking | Cost of a call |
|---|---|---|---|---|---|---|---|
| `claude-haiku-5-5` | 1.5 s | 3.2 s | 0 | 3629 | 91 | 0 | $0.00041 |

| Model | Eligible | Cases that failed `correct` (repeats failed of 3) |
|---|---|---|
| `claude-haiku-5-5` | **no** | `garbage` 3: nothing_applies [], unmapped ["asdf qwer zxcv 123 lorem??"] |

