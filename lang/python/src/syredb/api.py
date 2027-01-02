# API functionality
import datetime as dt
import json
import urllib.parse
import uuid
from dataclasses import dataclass
from enum import StrEnum
from typing import Any, Literal

import requests

from . import lib
from ._data import (
    Data as DataBase,
)
from ._data import (
    DataSchema,
    DataSchemaCardinality,
    DataSchemaField,
    Storage,
)

HTTP = "http://"
HTTPS = "https://"


class Visibility(StrEnum):
    Private = "private"
    Public = "public"


@dataclass(frozen=True)
class User:
    id: uuid.UUID
    email: str
    name: str | None = None


@dataclass(frozen=True)
class Project:
    id: uuid.UUID
    label: str
    description: str


@dataclass(frozen=True)
class UserProjectResources:
    projects: list[Project]
    users: list[User]


class Data(DataBase):
    """Data.

    Example:
        ```py
        from syredb.api import Data, Client

        df = get_values() # values collected from experiment
        owner = get_user_credentials() # user id of data owner

        client = Client(host="127.0.0.1", token="MY_SECRET_TOKEN")
        data = Data(client, "my_data_type") # initialize data as the given type
        data.add_tag("summary")
        data.set_property("count", 10)
        data.set_values(df_avg) # only valid for internally stored data

        client.insert(data)
        ```
    """

    def __init__(
        self,
        client: "Client",
        type: uuid.UUID | str,
        origin: uuid.UUID | str,
        visiblility: Visibility = Visibility.Private,
        timestamp: dt.datetime | None = None,
    ):
        if timestamp is None:
            timestamp = dt.datetime.now(tz=dt.UTC)

        try:
            info = client._data_info(type, origin)
        except requests.exceptions.HTTPError as err:
            res = err.response
            if res is None:
                raise

            res_err = res.json()
            app_err = lib.AppError(
                request_id=res_err["requestId"],
                code=res_err["code"],
                message=res_err["message"],
                payload=res_err["payload"],
            )
            if (
                res.status_code == requests.codes.not_found
                or res.status_code == requests.codes.unprocessable_entity
            ):
                err.add_note(app_err.message)

            raise
        except:
            raise

        match info["storage"]:
            case Storage.Table:
                cardinality = DataSchemaCardinality(info["schema"]["cardinality"])
                schema_fields = info["schema"]["fields"]
                fields = [
                    DataSchemaField(
                        field["label"],
                        field["dtype"],
                        field["required"],
                        field["nullable"],
                    )
                    for field in schema_fields
                ]
                schema = DataSchema(fields)

                super().__init__(schema=(cardinality, schema))
            case Storage.Files:
                sources = info["sources"]
                super().__init__(sources=sources)

        self.__data_type_id = info["type"]
        self._notes: list[tuple[Visibility, dt.datetime, str]] = []

        self.__data_origin_id = info["origin"]
        self.visibility = visiblility
        self.timestamp = timestamp

    def add_note(
        self,
        content: str,
        timestamp: dt.datetime | None = None,
        visibility: Visibility = Visibility.Private,
    ):
        """Add a note to the data.

        Args:
            content (str): Note content.
            timestamp (dt.datetime | None): Timestamp assosciated with the note. Defaults to None.
            visibility (Visibility): Note visibiltiy. Defaults to private.
        """
        if timestamp is None:
            timestamp = dt.datetime.now(tz=dt.UTC)

        self._notes.append((visibility, timestamp, content))

    def to_dict(self) -> dict[str, Any]:
        properties = [
            {"label": prop.label, "dtype": prop.dtype, "value": prop.value}
            for prop in self._properties
        ]
        notes = [
            {
                "visibility": visibility,
                "timestamp": timestamp.isoformat(),
                "content": content,
            }
            for (visibility, timestamp, content) in self._notes
        ]
        data = {
            "type": self.__data_type_id,
            "origin": self.__data_origin_id,
            "visibility": self.visibility,
            "timestamp": self.timestamp.isoformat(),
            "properties": properties,
            "tags": list(self._tags),
            "notes": notes,
        }

        if self.__sources is not None:
            data["storage"] = Storage.Files
            data["sources"] = [
                {"label": label, "sources": values}
                for label, values in self._values.items()
            ]
        elif self.__schema is not None:
            data["storage"] = Storage.Table
            data["fields"] = [
                {"label": label, "values": values}
                for label, values in self._values.items()
            ]
        else:
            raise RuntimeError("Invalid data")

        return data


class Client:
    API_PATH = "/api/client/"

    def __init__(
        self,
        host: str,
        email: str,
        password: str,
        expiration: dt.datetime,
        scheme: Literal["https://", "http://"] = HTTPS,
    ):
        self.scheme = scheme
        self.host = host
        self._authenticate_user(email, password, expiration)

    def __enter__(self):
        return self

    def __exit__(self, exc_type, exc, tb):
        url = urllib.parse.urljoin(self.api_url, "deactivate")
        data = {"token": self.__token}
        res = requests.post(url, data=data)
        res.raise_for_status()

    @property
    def api_url(self) -> str:
        return f"{self.scheme}{self.host}{self.API_PATH}"

    def _authenticate_user(
        self,
        email: str,
        password: str,
        expiration: dt.datetime,
    ):
        REL_PATH = "authenticate"
        url = urllib.parse.urljoin(self.api_url, REL_PATH)
        data = {
            "email": email,
            "password": password,
            "expiration": expiration.isoformat(),
        }
        res = requests.post(url, data=data)
        res.raise_for_status()

        self.__token = res.text

    def _data_info(
        self, data_type: uuid.UUID | str, origin: uuid.UUID | str
    ) -> dict[str, Any]:
        REL_PATH = "data/info"
        url = urllib.parse.urljoin(self.api_url, REL_PATH)
        params = {
            "token": self.__token,
            "data_type": data_type,
            "data_origin": origin,
        }
        res = requests.get(url, params=params)
        res.raise_for_status()
        return res.json()

    def user(self) -> User:
        REL_PATH = "user"
        url = urllib.parse.urljoin(self.api_url, REL_PATH)
        params = {"token": self.__token}
        res = requests.get(url, params=params)
        res.raise_for_status()

        body = res.json()
        return User(
            id=body["id"],
            email=body["email"],
            name=body["name"],
        )

    def user_projects(self) -> UserProjectResources:
        REL_PATH = "user-projects"
        url = urllib.parse.urljoin(self.api_url, REL_PATH)
        params = {"token": self.__token}
        res = requests.get(url, params=params)
        res.raise_for_status()

        body = res.json()
        projects = [
            Project(
                id=project["id"],
                label=project["label"],
                description=project["description"],
            )
            for project in body["projects"]
        ]
        users = [
            User(
                id=user["id"],
                email=user["email"],
                name=user["name"],
            )
            for user in body["users"]
        ]
        return UserProjectResources(projects=projects, users=users)

    def insert(
        self,
        data: Data,
    ):
        REL_PATH = "data"
        if len(data._values) == 0:
            raise ValueError("data values can not be empty")

        url = urllib.parse.urljoin(self.api_url, REL_PATH)
        fields = {
            "token": self.__token,
            "data": json.dumps(data.to_dict()),
        }
        res = requests.post(url, data=fields)
        res.raise_for_status()
