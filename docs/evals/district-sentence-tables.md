### The rule call

| Model | Effort | correct | first_attempt | Errors |
|---|---|---|---|---|
| `claude-haiku-5-5` | default | 51/51 | 45/45 | 0 |
| `claude-sonnet-5-5` | default | 51/51 | 45/45 | 0 |

| Model | Total, median | Total, p95 | Retried, left out | Input tokens | Output tokens | Of them thinking | Cost of a call |
|---|---|---|---|---|---|---|---|
| `claude-haiku-5-5` | 1.8 s | 4.7 s | 0 | 3629 | 240 | 158 | $0.00048 |
| `claude-sonnet-5-5` | 1.7 s | 6.9 s | 0 | 3629 | 81 | 0 | $0.00807 |

| Model | Eligible | Cases that failed `correct` (repeats failed of 3) |
|---|---|---|
| `claude-haiku-5-5` | yes |  |
| `claude-sonnet-5-5` | yes |  |

