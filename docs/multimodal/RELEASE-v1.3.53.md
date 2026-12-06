# v1.3.53 Creative Studio account and model discovery

Creative Studio can read the signed-in user's display name and available balance through a scoped account endpoint. Its model discovery endpoint reuses gateway listing and checks group access before returning the model list. Discovery does not create a billing key.

Creative Studio can explicitly switch accounts through the existing Sub2API login flow. Signing out checks the browser's expected account before revoking its grant.

This release adds no database migration and carries forward the previous model gateway billing verification.
