# This fixture only changes local Terraform state. No cloud provider is used.
terraform {
  required_version = ">= 1.4.0"
}

resource "terraform_data" "policy_gate_demo" {
  input = "local-policy-gate-demo"
}
