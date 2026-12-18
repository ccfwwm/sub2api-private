FROM node:22-alpine AS runtime

WORKDIR /app
COPY docs-web/server.mjs /app/server.mjs
COPY docs-web/index.html /app/index.html
COPY docs-web/app.mjs docs-web/styles.css /app/
COPY docs/multimodal/imagevideo-content.json /app/content.json
COPY docs-web/general-content.json /app/general-content.json
COPY docs-web/knowledge-content.json /app/knowledge-content.json
COPY frontend/public/examples/imagevideo.py frontend/public/examples/imagevideo.mjs /app/examples/

EXPOSE 8080

CMD ["node", "/app/server.mjs"]

FROM runtime AS production
RUN apk upgrade --no-cache && rm -rf /usr/local/lib/node_modules/npm /opt/yarn*
USER 1000:1000

FROM runtime AS standard
