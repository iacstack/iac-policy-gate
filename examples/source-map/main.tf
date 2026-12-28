# Educational source fixture; not an instruction to create cloud resources.
resource "aws_s3_bucket_public_access_block" "example" {
  bucket              = aws_s3_bucket.example.id
  block_public_policy = false
}

resource "aws_s3_bucket" "example" {
  bucket = "synthetic-policy-gate-example"
}
