package rules

import (
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/helper"
)

func TestStegraConsistentRequiredProviderStyle(t *testing.T) {
	rule := NewStegraConsistentRequiredProviderStyleRule()
	const message = "use a multiline declaration to match the other entries in required_providers"
	for _, tc := range []struct {
		name   string
		file   string
		config string
		issues helper.Issues
	}{
		{
			name: "mixed styles flag the inline declaration even when it appears first",
			file: "providers.tf",
			config: `terraform {
  required_providers {
    random = { source = "hashicorp/random", version = "3.9.0" }
    aws = {
      source  = "hashicorp/aws"
      version = "6.62.0"
    }
  }
}`,
			issues: helper.Issues{{
				Rule: rule, Message: message,
				Range: hcl.Range{Filename: "providers.tf", Start: hcl.Pos{Line: 3, Column: 5}, End: hcl.Pos{Line: 3, Column: 11}},
			}},
		},
		{
			name: "all inline",
			file: "providers.tf",
			config: `terraform {
  required_providers {
    random = { source = "hashicorp/random", version = "3.9.0" }
    aws    = { source = "hashicorp/aws", version = "6.62.0" }
  }
}`,
			issues: helper.Issues{},
		},
		{
			name: "all multiline with an unrelated inline object",
			file: "providers.tf",
			config: `terraform {
  required_providers {
    random = {
      source = "hashicorp/random"
    }
    aws = {
      source = "hashicorp/aws"
    }
  }
}
locals {
  settings = { enabled = true }
}`,
			issues: helper.Issues{},
		},
		{
			name: "Terraform JSON is not checked for HCL layout",
			file: "providers.tf.json",
			config: `{"terraform":{"required_providers":{
  "random":{"source":"hashicorp/random"},
  "aws":{
    "source":"hashicorp/aws"
  }
}}}`,
			issues: helper.Issues{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runner := helper.TestRunner(t, map[string]string{tc.file: tc.config})
			if err := rule.Check(runner); err != nil {
				t.Fatal(err)
			}
			helper.AssertIssues(t, tc.issues, runner.Issues)
		})
	}
}
