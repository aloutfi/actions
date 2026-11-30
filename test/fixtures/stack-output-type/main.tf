# One root output whose value is applied as an object. generate.sh then plans
# the same value as a map: terraform plans an update (exit 2) whose before and
# after are equal.

locals {
  endpoints = { api = "https://api.example", web = "https://web.example" }
}

output "endpoints" {
  value = local.endpoints
}
