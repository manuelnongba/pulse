import requests, time, socket, psutil, subprocess
from datetime import datetime, timezone

API_URL = "http://host.docker.internal:8080/logs"
HOST = socket.gethostname()

def collect_metrics():
    return {"cpu": psutil.cpu_percent(interval=1), "memory": psutil.virtual_memory().percent}

def collect_dmesg():
    try:
        res = subprocess.run(["dmesg", "-T", "--level=err,warn"], capture_output=True, text=True, timeout=5)
        return res.stdout
    except Exception:
        return ""

def collect_syslog_lines(limit=200):
    for path in ('/var/log/syslog', '/var/log/system.log'):
        try:
            with open(path, 'r') as f:
                return ''.join(f.readlines()[-limit:])
        except FileNotFoundError:
            continue
    return ''

def send(payload):
    try:
        r = requests.post(API_URL, json=payload, timeout=5)
        print('sent', r.status_code)
    except Exception as e:
        print('send err', e)

if __name__ == '__main__':
    while True:
        entry = {
            "host": HOST,
            "source": "agent",
            "message": {
                "metrics": collect_metrics(),
                "dmesg": collect_dmesg()[:10000],
                "syslog": collect_syslog_lines(100)
            },
            "level": "info",
            "timestamp": datetime.now(timezone.utc).isoformat()
        }
        send(entry)
        time.sleep(15)
