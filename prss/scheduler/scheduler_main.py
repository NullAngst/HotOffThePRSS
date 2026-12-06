# Entry point of the scheduler process. Started by scheduler.py in the
# project folder, which is what Docker and systemd run.

import sys
import signal

from prss.scheduler.feed_scheduler import FeedScheduler
from prss.scheduler.scheduler_log import log


def main():
    sys.stdout.reconfigure(line_buffering=True)
    sched = FeedScheduler()

    def _stop(signum, frame):
        log(f"Received signal {signum}; finishing current checks.")
        sched.stop.set()

    signal.signal(signal.SIGTERM, _stop)
    signal.signal(signal.SIGINT, _stop)
    sched.run()
