# cURL Cheat Sheet for Backend Developers

## Essential Flags Reference

| Flag | Long Form | Purpose |
| :--- | :--- | :--- |
| `-i` | `--include` | Include HTTP response headers & status code in output |
| `-X` | `--request` | Set the HTTP method (`GET`, `POST`, `PUT`, `DELETE`, etc.) |
| `-H` | `--header` | Add custom headers (e.g., `Content-Type`, `Authorization`) |
| `-d` | `--data` | Send request body data (defaults method to `POST`) |
| `-L` | `--location` | Follow HTTP redirects (301/302) |
| `-s` | `--silent` | Mute the progress meter (useful when piping to tools like `jq`) |
| `-v` | `--verbose` | Print the full TCP connection, request, and response details |

---

## Common Recipes

### 1. Simple GET (with response headers)
```bash
curl -i http://localhost:8080/healthz