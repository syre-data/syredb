# Inserting data using the `api` module.
# %%
import datetime as dt

from syredb import api

# %%
expiration = dt.datetime.now(tz=dt.UTC) + dt.timedelta(hours=1)
c = api.Client(
    "127.0.0.1:3000", "user@mylab.edu", "password", expiration, scheme=api.HTTP
)
# %%
user = c.user()
print(user)

# %%
projects = c.user_projects()
print(projects)

# %%
data = api.Data(c, type="PL", origin="pl_setup")
# %%
data.set_values(
    {"wavelength": [500, 600, 700, 800, 900], "counts": [1000, 1100, 1500, 1100, 1000]}
)
# %%
c.insert(data)

# %%
