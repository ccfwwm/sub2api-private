# Sub2API v1.3.67

- Merge upstream v0.2.28, including Composite account pools, Ollama Cloud, Responses and WebSocket improvements, and frontend dependency updates.
- Expand the two channel-monitor provider constraints to accept Ollama Cloud and keep ImageVideo enabled.
- Build and validate hardened production images in GitHub Actions. Reuse the current documentation image when its build inputs are identical.
- Run v1.3.67 through the reviewed migration deployment. Later application-only deployments use the normal production workflow.
