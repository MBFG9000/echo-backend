"""Exercise the Activity API against a disposable Echo server with migrations applied."""

from concurrent.futures import ThreadPoolExecutor
import json
import os
import unittest
from urllib.error import HTTPError
from urllib.parse import urlencode
from urllib.request import Request, urlopen


BASE_URL = os.environ.get("BASE_URL", "http://localhost:8080").rstrip("/")


class NotificationSmokeTest(unittest.TestCase):
    def request(self, method, path, status=200, token=None, body=None):
        headers = {}
        if token:
            headers["Authorization"] = f"Bearer {token}"
        data = None
        if body is not None:
            headers["Content-Type"] = "application/json"
            data = json.dumps(body).encode()
        request = Request(BASE_URL + path, data=data, headers=headers, method=method)
        try:
            response = urlopen(request, timeout=15)
        except HTTPError as error:
            response = error
        with response:
            payload = json.load(response)
            self.assertEqual(response.status, status, f"{method} {path}: {payload}")
            return payload

    def unread_count(self, token):
        return self.request("GET", "/notifications/unread-count", token=token)["unreadCount"]

    def test_authentication(self):
        for method, path in [
            ("GET", "/notifications"),
            ("GET", "/notifications/unread-count"),
            ("POST", "/notifications/read"),
            ("POST", "/notifications/read-all"),
        ]:
            with self.subTest(method=method, path=path):
                self.request(method, path, status=401)
                self.request(method, path, status=401, token="invalid-token")

    def test_notification_lifecycle(self):
        self.request("GET", "/health")
        owner = self.request("POST", "/auth/register", status=201)
        actor = self.request("POST", "/auth/register", status=201)
        owner_token, actor_token = owner["token"], actor["token"]
        content = "Activity notifications smoke test post"
        post = self.request("POST", "/posts", status=201, token=owner_token, body={"content": content})
        post_id = post["id"]

        def react(token, kind="upvote"):
            return self.request("POST", "/posts/react", token=token, body={"postId": post_id, "kind": kind})

        def reply(token, content):
            return self.request(
                "POST", "/posts/replies/create", status=201, token=token, body={"postId": post_id, "content": content}
            )

        # Self-interactions and downvotes do not notify.
        react(owner_token)
        reply(owner_token, "A reply by the author")
        react(actor_token, "downvote")
        self.assertEqual(self.unread_count(owner_token), 0)

        # Upvotes are deduplicated, even after changing vote.
        with ThreadPoolExecutor(max_workers=3) as pool:
            list(pool.map(react, [actor_token] * 3))
        react(actor_token, "downvote")
        react(actor_token)
        self.assertEqual(self.unread_count(owner_token), 1)
        after_reactions = self.request("POST", "/posts/get", body={"id": post_id})
        self.assertEqual(after_reactions["score"], 2)

        # Another user's reply notifies and appears first.
        reply(actor_token, "A reply from another session")
        self.assertEqual(self.unread_count(owner_token), 2)
        page = self.request("GET", "/notifications?limit=1", token=owner_token)
        first = page["notifications"][0]
        self.assertEqual(first["type"], "reply")
        self.assertFalse(first["read"])
        self.assertEqual(first["actorPseudonym"], actor["pseudonym"])
        self.assertEqual(first["postId"], post_id)
        self.assertEqual(first["postPreview"], content)
        self.assertEqual(
            set(first), {"id", "type", "actorPseudonym", "postId", "postPreview", "createdAt", "read"}
        )
        self.assertTrue(page["nextCursor"])
        query = urlencode({"limit": 1, "cursor": page["nextCursor"]})
        older = self.request("GET", f"/notifications?{query}", token=owner_token)
        self.assertEqual([item["type"] for item in older["notifications"]], ["upvote"])
        self.assertEqual(older["nextCursor"], "")
        self.request("GET", "/notifications?cursor=bad", token=owner_token, status=400)
        self.request("GET", "/notifications?limit=101", token=owner_token, status=400)

        # Notifications are scoped to the recipient.
        self.assertEqual(self.unread_count(actor_token), 0)
        self.assertEqual(self.request("GET", "/notifications", token=actor_token)["notifications"], [])
        self.request("POST", "/notifications/read", token=actor_token, status=404, body={"id": first["id"]})
        self.request("POST", "/notifications/read-all", token=actor_token)
        self.assertEqual(self.unread_count(owner_token), 2)

        # Read operations update the inbox and are idempotent.
        for _ in range(2):
            self.request("POST", "/notifications/read", token=owner_token, body={"id": first["id"]})
        self.assertEqual(self.unread_count(owner_token), 1)
        items = self.request("GET", "/notifications", token=owner_token)["notifications"]
        self.assertEqual([item["read"] for item in items], [True, False])
        for _ in range(2):
            self.request("POST", "/notifications/read-all", token=owner_token)
        self.assertEqual(self.unread_count(owner_token), 0)
        items = self.request("GET", "/notifications", token=owner_token)["notifications"]
        self.assertEqual([item["read"] for item in items], [True, True])

        # Replies, feeds, and deletion continue to work.
        replies = self.request("POST", "/posts/replies/list", body={"postId": post_id})["replies"]
        self.assertEqual(len(replies), 2)
        self.request("POST", "/feed/latest", body={"limit": 10})
        self.request("POST", "/feed/trending", body={"limit": 10})
        self.request("POST", "/posts/delete", token=owner_token, body={"id": post_id})
        self.assertEqual(self.request("GET", "/notifications", token=owner_token)["notifications"], [])


if __name__ == "__main__":
    unittest.main(verbosity=2)
