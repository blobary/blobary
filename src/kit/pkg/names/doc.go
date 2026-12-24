// Package names models OCI distribution names and references.
//
// See https://github.com/opencontainers/distribution-spec/blob/main/spec.md#endpoints
//
// Models:
//   - Namespace (created by Scope) fixes the target registry working scope;
//   - Repository (created by Repo) identifies a target repository in a registry;
//   - Ref (created by Tag, Digest) identifies a target manifest reference.
//
// Parsing:
//   - Parse parses qualified references with optional components;
//   - RequireRegistry, RequireRepository, RequireTag and RequireDigest declare
//     the parts a reference must contain.
//
// Validation:
//   - ValidateRegistry validates a registry host;
//   - ValidateNamespace validates a registry scope;
//   - ValidateRepository validates a repository name;
//   - ValidateTag validates a tag name;
//   - ValidateDigest validates a digest string.
package names
