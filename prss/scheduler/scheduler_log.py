# Scheduler log lines go to stdout, which Docker collects.

def log(msg):
    print(msg, flush=True)
