// Package reference models OCI distribution references.
//
// See https://github.com/opencontainers/distribution-spec/blob/main/spec.md#endpoints
//
// Models:
//   - Namespace, creates by Scope, used to fix target registry working scope;
//   - Repository, creates by Repo, used to identify target repository in a registry;
//   - Ref, creates by Tag, Digest, used to identify target manifest reference;
//
// Reference parsing:
//   - Parse function used to parse fully qualified references with optional
//     components.
//
// Validation:
//   - ValidateRegistry - validates registry host.
//   - ValidateNamespace - validates registry scope.
//   - ValidateRepository - validates repository name.
//   - ValidateTag - validates tag name.
package reference
