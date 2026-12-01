### The rule call

| Model | Effort | correct | first_attempt | Errors |
|---|---|---|---|---|
| `claude-haiku-5-5` | default | 45/48 | 42/42 | 0 |
| `claude-sonnet-5-5` | default | 45/48 | 42/42 | 0 |

| Model | Total, median | Total, p95 | Retried, left out | Input tokens | Output tokens | Of them thinking | Cost of a call |
|---|---|---|---|---|---|---|---|
| `claude-haiku-5-5` | 2.1 s | 6.3 s | 0 | 3529 | 227 | 156 | $0.00047 |
| `claude-sonnet-5-5` | 1.5 s | 7.0 s | 0 | 3529 | 84 | 0 | $0.00788 |

| Model | Eligible | Cases that failed `correct` (repeats failed of 3) |
|---|---|---|
| `claude-haiku-5-5` | **no** | `en-district-not-city` 3: rule [purchase did 30], unmapped ["people in Kadıköy"]; rule [purchase did 30], unmapped ["in Kadıköy"] |
| `claude-sonnet-5-5` | **no** | `en-district-not-city` 3: rule [purchase did 30], unmapped ["people in Kadıköy"] |

### The copy call

| Model | Effort | correct | valid | first_attempt | language | offer | no_invented | clean | note | Errors |
|---|---|---|---|---|---|---|---|---|---|---|
| `claude-haiku-5-5` | default | 43/45 | 45/45 | 45/45 | 45/45 | 45/45 | 45/45 | 6/6 | 4/6 | 0 |
| `claude-sonnet-5-5` | default | 44/45 | 45/45 | 45/45 | 45/45 | 44/45 | 45/45 | 6/6 | 6/6 | 0 |

| Model | Total, median | Total, p95 | First text, median | First text, p95 | Retried, left out | Input tokens | Output tokens | Of them thinking | Cost of a call |
|---|---|---|---|---|---|---|---|---|---|
| `claude-haiku-5-5` | 4.4 s | 6.0 s | 3.7 s | 5.3 s | 0 | 859 | 696 | 517 | $0.00043 |
| `claude-sonnet-5-5` | 4.5 s | 7.2 s | 2.8 s | 4.7 s | 0 | 859 | 340 | 0 | $0.00515 |

| Model | Eligible | Cases that failed `correct` (repeats failed of 3) |
|---|---|---|
| `claude-haiku-5-5` | **no** | `note-shorter` 2: note |
| `claude-sonnet-5-5` | yes | `en-cart-no-purchase` 1: offer |

### Cost of a campaign

| Model for both calls | Median over the cases | Per 1,000 campaigns |
|---|---|---|
| `claude-haiku-5-5` | $0.00089 | $0.89 |
| `claude-sonnet-5-5` | $0.01342 | $13.42 |
