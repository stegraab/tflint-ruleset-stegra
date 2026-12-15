package rules

import (
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// StegraConsistentRequiredProviderStyleRule requires multiline object declarations in required_providers.
type StegraConsistentRequiredProviderStyleRule struct{ tflint.DefaultRule }

func NewStegraConsistentRequiredProviderStyleRule() *StegraConsistentRequiredProviderStyleRule {
	return &StegraConsistentRequiredProviderStyleRule{}
}

func (*StegraConsistentRequiredProviderStyleRule) Name() string {
	return "stegra_consistent_required_provider_style"
}

func (*StegraConsistentRequiredProviderStyleRule) Enabled() bool { return false }

func (*StegraConsistentRequiredProviderStyleRule) Severity() tflint.Severity { return tflint.ERROR }

func (*StegraConsistentRequiredProviderStyleRule) Link() string {
	return "https://github.com/stegraab/tflint-ruleset-stegra#rules"
}

func (r *StegraConsistentRequiredProviderStyleRule) Check(runner tflint.Runner) error {
	files, err := runner.GetFiles()
	if err != nil {
		return err
	}

	for _, file := range files {
		body, ok := file.Body.(*hclsyntax.Body)
		if !ok {
			continue // JSON has no HCL layout convention.
		}
		for _, terraformBlock := range body.Blocks {
			if terraformBlock.Type != "terraform" {
				continue
			}
			for _, block := range terraformBlock.Body.Blocks {
				if block.Type != "required_providers" {
					continue
				}
				for _, attr := range block.Body.Attributes {
					object, ok := attr.Expr.(*hclsyntax.ObjectConsExpr)
					if ok && object.OpenRange.Start.Line != object.Range().End.Line {
						continue
					}
					if err := runner.EmitIssue(r, "use a multiline object for each required_providers declaration", attr.NameRange); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}
