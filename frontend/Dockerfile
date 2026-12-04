# syntax=docker/dockerfile:1
FROM oven/bun:1 AS build
WORKDIR /src
COPY package.json bun.lock ./
RUN bun install --frozen-lockfile
COPY . .
# MediaPipe wasm comes from the installed package; the two models are fetched here so git stays small.
RUN mkdir -p static/mediapipe/wasm && cp node_modules/@mediapipe/tasks-vision/wasm/* static/mediapipe/wasm/
ADD https://storage.googleapis.com/mediapipe-models/face_landmarker/face_landmarker/float16/latest/face_landmarker.task static/mediapipe/
ADD https://storage.googleapis.com/mediapipe-models/image_segmenter/hair_segmenter/float32/latest/hair_segmenter.tflite static/mediapipe/
RUN bun run build

FROM nginx:1.27-alpine
COPY --from=build /src/build /usr/share/nginx/html
# The image entrypoint fills ${...} in this file and writes it to /etc/nginx/conf.d/default.conf.
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
ENV NGINX_ENVSUBST_FILTER="^(PORT|API_URL|API_HOST|FIREBASE_)"
