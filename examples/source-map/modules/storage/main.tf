# Source corresponding to the synthetic nested/repeated instance test.
resource "aws_s3_bucket_public_access_block" "example" {
  count               = 2
  bucket              = "synthetic-policy-gate-example"
  block_public_policy = false
}
