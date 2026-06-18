# Debug Log Collector

通用 debug-mode 日志收集服务，Docker 常驻运行。所有埋点通过 HTTP POST 写入，日志同步到宿主机 `{project_root}/.claude/debug.log`。

## Quick Start

```bash
./scripts/start.sh
curl http://127.0.0.1:7242/health
```

同一局域网内的手机或其它设备可直接访问宿主机 IP，例如：

```bash
curl http://<this-mac-lan-ip>:7242/health
```

停止：

```bash
./scripts/stop.sh
```

## API

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | 健康检查 |
| POST | `/log` | append 一行日志 |
| DELETE | `/log?projectRoot=...` | 清空指定项目 log |
| GET | `/log?projectRoot=...` | 读取 log（Agent 通常直接读本地文件） |

### POST /log

```json
{
  "projectRoot": "/Users/sen/Documents/project/yunchuangzhimei/xlive/xlive-app",
  "message": "[DEBUG H1] userId=123 status=active",
  "data": { "userId": 123 }
}
```

`projectRoot` 必须是 `~/Documents` 下的绝对路径（与 Docker volume 挂载一致）。

## Instrumentation Templates

### JavaScript / TypeScript

```javascript
// #region DEBUG
fetch('http://127.0.0.1:7242/log',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({projectRoot:'/ABS/PATH/TO/PROJECT',message:'[DEBUG H1] key='+value})}).catch(()=>{});
// #endregion DEBUG
```

### Python

```python
# #region DEBUG
import urllib.request, json
urllib.request.urlopen(urllib.request.Request('http://127.0.0.1:7242/log',json.dumps({'projectRoot':'/ABS/PATH/TO/PROJECT','message':'[DEBUG H1] key='+str(value)}).encode(),{'Content-Type':'application/json'},method='POST'))
# #endregion DEBUG
```

### Dart / Flutter

```dart
// #region DEBUG
import 'dart:convert'; import 'package:http/http.dart' as http;
http.post(Uri.parse('http://127.0.0.1:7242/log'),headers:{'Content-Type':'application/json'},body:jsonEncode({'projectRoot':'/ABS/PATH/TO/PROJECT','message':'[DEBUG H1] key=$value'}));
// #endregion DEBUG
```

物理手机调试时，`127.0.0.1` 指向手机自身；请改用宿主机局域网 IP，例如 `http://<this-mac-lan-ip>:7242/log`。

## Clear Log Before Reproduction

```bash
curl -X DELETE 'http://127.0.0.1:7242/log?projectRoot=/ABS/PATH/TO/PROJECT'
```

## Configuration

Environment variables (set in `docker-compose.yml`):

| Variable | Default | Description |
|----------|---------|-------------|
| `HOST_ROOT` | `/Users/sen/Documents` | 宿主机挂载根路径 |
| `MOUNT_ROOT` | `/data/documents` | 容器内对应路径 |
| `PORT` | `7242` | 监听端口 |

## Related

Used with [claude-code-debug-mode](https://github.com/doraemonkeys/claude-code-debug-mode) skill.
