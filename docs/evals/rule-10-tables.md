### The rule call

| Model | Effort | correct | first_attempt | Errors |
|---|---|---|---|---|
| `claude-haiku-5-5` | default | 160/160 | 140/140 | 0 |
| `claude-sonnet-5-5` | default | 160/160 | 140/140 | 0 |

| Model | Total, median | Total, p95 | Retried, left out | Input tokens | Output tokens | Of them thinking | Cost of a call |
|---|---|---|---|---|---|---|---|
| `claude-haiku-5-5` | 2.1 s | 4.7 s | 0 | 3633 | 233 | 157 | $0.00048 |
| `claude-sonnet-5-5` | 1.6 s | 7.9 s | 0 | 3633 | 81 | 0 | $0.00807 |

| Model | Eligible | Cases that failed `correct` (repeats failed of 10) |
|---|---|---|
| `claude-haiku-5-5` | yes |  |
| `claude-sonnet-5-5` | yes |  |

