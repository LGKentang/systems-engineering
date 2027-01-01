import requests

MAX_TIMEOUT_SEC=2

urls_file = open("urls.txt","r").read()


if __name__ == "__main__":
    

    for url in urls_file.split():
        if (url.startswith("http:")):
            print(f"don't use http, tried to request {url}")
            continue

        try:
            res = requests.get(url, timeout=MAX_TIMEOUT_SEC)
            # res.raise_for_status()
            print(f'URL: {url}, Status Code: {res.status_code}')
        except requests.exceptions.RequestException as e:
            print(e)

