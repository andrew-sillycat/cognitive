# OCR provider contract

`run ocr` implements the JSON contract consumed by `CommandDocumentOCR`.
It uses local Tesseract as a small development fallback. Install the matching
Tesseract language data before enabling a language; the provider fails closed
when requested data is missing. Production deployments can replace this
directory with a PaddleOCR-compatible command without changing the Go runtime.
