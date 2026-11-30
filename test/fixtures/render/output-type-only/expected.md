<!-- tf-plan:output-type-only :: default -->
<!-- tfpr:plan@1 {"key":"output-type-only:default","sha":"","head_sha":"","tree":"","exit":2,"status":"outputs_only","units":1,"apply":["."],"provisional":[],"planset":"","fp":"sha256:8184102f7b0d377e6969414a59da60f234ce28eb5ce330487e29647de22d7718","run":"","attempt":0} -->
### 🔸 Terraform plan · `output-type-only` (`default`) · No resource changes; 1 output changes. Downstream `terraform_remote_state` readers are affected
[job log](https://ci.example/run/1234/job/5678) · [full plan](https://ci.example/run/1234#summary) · [plan.txt](https://ci.example/run/1234/artifacts/plan.txt) · tfpr dev · [terraform 1.17.1](https://github.com/hashicorp/terraform/releases/tag/v1.17.1) · redaction: none

| Add | Change | Destroy | Replace | Import | Move | Forget | Outputs | Drift |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 0 | 0 | 0 | 0 | 0 | 0 | 0 | 1 | 0 |

<details><summary>Plan output for output-type-only</summary>

```terraform

No changes. Your infrastructure matches the configuration.

Terraform has compared your real infrastructure against your configuration
and found no differences, so no changes are needed.
```

</details>

Outputs: `endpoints` (update, type only)
