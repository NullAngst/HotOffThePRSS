# Scheduler entry point, kept at this path so existing setups keep working:
# python scheduler.py
#
# Checks feeds on their interval and posts new articles to their
# destinations. Only one scheduler runs per data folder; a second one waits
# until the first exits. The loop itself lives in prss/scheduler.

from prss.scheduler.scheduler_main import main

if __name__ == "__main__":
    main()
