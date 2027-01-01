The task

Write check.py, a Python script that checks a list of URLs and prints what each one returned.

It should:

Read URLs from urls.txt, one per line.
Send a GET request to each one.
Print the URL and its status code.
If there's no response, print failed with a short reason and carry on to the next URL.
Give up on any URL that takes longer than 5 seconds.
Skip blank lines.

Rules: 20 minutes, no AI and no autocomplete. The official docs are fine.

The URLs

There's no special API. Put these public test addresses in urls.txt:

https://example.com
https://httpbin.org/status/404
https://httpbin.org/status/500

https://httpbin.org/delay/10
https://this-site-does-not-exist.test

The blank line is there on purpose. httpbin is a free testing site that returns whatever you ask for, so /status/404 always gives a 404.

What you should see
URL	Result
example.com	200
/status/404	404
/status/500	500
/delay/10	failed: too slow
this-site-does-not-exist.test	failed: could not connect

httpbin can be slow or down at times. If all its URLs fail or return 503, it's probably the site and not your code.

You're done when the script gets to the end without crashing and every URL has a result. Get the first URL working, then add the rest one requirement at a time.

If you run out of time, stop and paste what you have, along with any error message. Good luck!