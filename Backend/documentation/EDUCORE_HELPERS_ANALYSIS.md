# EDUCORE Helpers Analysis

## Inspection evidence

Inspected every Go source file in the EDUCORE backend `helpers/` directory. It contains one source file: `jwt.go`.

| Original file | Function | Behavior | Dependencies |
|---|---|---|---|
| `helpers/jwt.go` | `GenerateJWT(role models.Role, sub string, expiresIn int64, isRefreshToken bool) (string, error)` | Chooses the access or refresh secret from `infra.Configurations`, creates HS256 MapClaims (`sub`, `nbf`, `exp`, `isRefreshToken`, `role`), signs and returns the JWT. | EDUCORE `infra.Configurations`; EDUCORE `models.Role`; `time`; `github.com/golang-jwt/jwt`. |

## Classification

### A. Reuse directly

None. The sole helper is tightly coupled to EDUCORE's role type and package paths, and its behavior does not add the inventory system's user ID claim or token-hash persistence needs.

### B. Adapt

- `helpers/jwt.go` / `GenerateJWT`: adapted as `helpers.GenerateJWT` in `helpers/jwt.go`. It retains separate access/refresh secrets, HS256, subject, not-before, expiration, and refresh-token claims; it accepts inventory `userID` and role string. The service passes the configured expiration time.
- This adaptation follows EDUCORE's helper location and function-oriented style; it is not copied verbatim.

### C. Do not reuse

None among the inspected EDUCORE helper functions. There are no school-specific helper functions in its `helpers/` directory. EDUCORE's password hashing and comparison are performed directly in `service/user.go`, not in `helpers/`.

### D. Create new helpers

| New helper | Purpose | Dependencies | Reason |
|---|---|---|---|
| `helpers.RandomToken` (`helpers/jwt.go`) | Generate cryptographically random opaque bytes encoded as hex. | `crypto/rand`, `encoding/hex` | No equivalent in EDUCORE; introduced for token-storage support. |
| `helpers.TokenHash` (`helpers/jwt.go`) | SHA-256 hash an opaque token before storage. | `crypto/sha256`, `encoding/hex` | No equivalent in EDUCORE. |
| `helpers.Error`, `helpers.Success` (`helpers/response.go`) | Write the existing `{message,is_success,data}` Gin response convention. | Gin | EDUCORE emits these response maps inline in handlers; this centralizes that same shape in this backend. |

## Other concerns reviewed

- **Password hashing/verification:** EDUCORE performs BCrypt calls in its user service. Inventory follows that service-level pattern; no helper is needed.
- **JWT validation:** EDUCORE validates JWTs in `middlewares/authenticate.go`; inventory likewise validates in `middlewares/authenticate.go`. It is middleware behavior, not a helper.
- **Role checking:** EDUCORE checks allowed role strings in `middlewares/role.go`; inventory's `middlewares/role.go` follows that location and pattern.
- **Permissions:** EDUCORE has no helper for fine-grained permissions, and the current inventory backend does not enforce the `Permission`/`RolePermission` records.
- **Validation, pagination, file handling, barcode generation, reference generation:** EDUCORE has no corresponding helper in its helpers folder. Inventory currently relies on Gin binding, handler pagination, a transaction-local reference generator, and no file/barcode helper.
- **Error handling:** EDUCORE constructs error responses inline. Inventory's new response helper standardizes the same style, rather than copying a helper that does not exist.

## Important implementation note

The current login service generates a returned refresh JWT but stores a hash of a separate random token. The refresh route does not consult the stored hash, and logout/revocation/rotation are not implemented. The helper analysis documents source behavior; it does not claim that persisted refresh tokens are presently effective.
