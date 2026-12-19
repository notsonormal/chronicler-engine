
## 1 copy/copies (n per kind = 3)
| kind | n | targeted median | targeted max | all median | all max |
|---|--:|--:|--:|--:|--:|
| domain-type | 3 | 0.30 | 0.30 | 6.96 | 9.31 |
| http-handler | 3 | 0.95 | 0.98 | 3.81 | 4.86 |
| template-view | 3 | 0.52 | 0.60 | 4.51 | 4.65 |
| shared-type | 3 | 0.38 | 0.39 | 7.77 | 9.91 |
| **overall** | 12 | 0.45 (p90 0.95) | 0.98 | 5.88 (p90 9.31) | 9.91 |

Memory: idle anon 1.356 GiB, peak anon 1.514 GiB, anon growth 0.158 GiB; memory.current idle 7.828, peak 7.999, delta 0.171 GiB. Load before 2.23, max during 4.24; rustc max 0; wall 81 s; errors 0, retries 0

## 3 copy/copies (n per kind = 9)
| kind | n | targeted median | targeted max | all median | all max |
|---|--:|--:|--:|--:|--:|
| domain-type | 9 | 1.15 | 2.01 | 21.56 | 29.18 |
| http-handler | 9 | 3.44 | 4.90 | 12.42 | 14.62 |
| template-view | 9 | 1.76 | 2.81 | 14.17 | 14.89 |
| shared-type | 9 | 1.40 | 1.76 | 24.84 | 32.39 |
| **overall** | 36 | 1.42 (p90 3.61) | 4.90 | 17.20 (p90 29.03) | 32.39 |

Memory: idle anon 1.358 GiB, peak anon 1.781 GiB, anon growth 0.424 GiB; memory.current idle 7.808, peak 8.000, delta 0.192 GiB. Load before 3.45, max during 11.91; rustc max 0; wall 254 s; errors 0, retries 0