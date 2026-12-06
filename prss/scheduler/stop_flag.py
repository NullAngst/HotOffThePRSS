# Set when the scheduler is asked to stop. Long loops check it so a docker
# stop finishes the current post and leaves the rest for the next start.

import threading

STOP = threading.Event()
