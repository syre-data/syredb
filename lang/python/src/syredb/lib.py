from dataclasses import dataclass
from typing import Any


@dataclass(frozen=True)
class AppError:
    request_id: str
    code: str
    message: str
    payload: Any
