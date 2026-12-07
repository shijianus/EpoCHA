# Development evaluator only. Building this image installs new packages and
# requires separate user authorization under AGENTS.md. No auto-pull runner.
FROM ubuntu:24.04@sha256:68ee22004a9109b44973313b02ff7b1de250f1de0f5ecb628d73f579aaff33ac
RUN apt-get update && apt-get install -y --no-install-recommends tesseract-ocr tesseract-ocr-eng && rm -rf /var/lib/apt/lists/*
RUN { cat /etc/os-release; dpkg-query -W -f='${Package} ${Version} ${Architecture}\n' tesseract-ocr tesseract-ocr-eng; tesseract --version; sha256sum /usr/share/tesseract-ocr/*/tessdata/eng.traineddata; } > /TOOL_FINGERPRINT.txt 2>&1
COPY run-images.sh /run-images.sh
RUN chmod 755 /run-images.sh
ENV OMP_THREAD_LIMIT=1
ENTRYPOINT ["/run-images.sh"]
