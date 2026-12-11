from pathlib import Path
import subprocess,json
root=Path(__file__).resolve().parents[1]
subprocess.run(["go","run","github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.4.1","-generate","types,std-http-server","-package","api","-o","internal/api/notes.gen.go","api/openapi.yaml"],cwd=root,check=True)
subprocess.run(["go","run","./scripts/strip"],cwd=root,check=True)
assets={"Spec":root/"api/openapi.yaml","Bundle":root/"docs/swagger-ui-bundle.js","Style":root/"docs/swagger-ui.css"}
text="package api\n"+"\n".join("const "+name+" = "+json.dumps(path.read_text(encoding="utf-8"),ensure_ascii=False) for name,path in assets.items())+"\n"
(root/"internal/api/assets.gen.go").write_text(text,encoding="utf-8")
subprocess.run(["gofmt","-w","internal/api"],cwd=root,check=True)
