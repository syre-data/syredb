import { Routes, Route } from "react-router";
import Dashboard from "./Dashboard";
import Users from "../user/Users";
import UserCreate from "../user/UserCreate";
import ProjectCreate from "../project/ProjectCreate";
import Project from "../project/Project";
import ProjectSettings from "../project/ProjectEdit";
import ProjectDataCreate from "../project/ProjectDataCreate";
import DataSchemaCreate from "../data_schema/DataSchemaCreate";
import DataSchema from "../data_schema/DataSchema";
import DataSchemaEdit from "../data_schema/DataSchemaEdit";
import DataSchemas from "../data_schema/DataSchemas";
import NotFound from "./NotFound";
import UserEdit from "../user/UserEdit";
import User from "../user/User";
import DataTypes from "../data_type/DataTypes";
import DataTypeCreate from "../data_type/DataTypeCreate";
import DataType from "../data_type/DataType";
import DataTypeTransforms from "../transform/DataTypeTransforms";
import DataTypeTransformCreate from "../transform/DataTypeTransformCreate";
import Profile from "../user/Profile";
import DataTypeEdit from "../data_type/DataTypeEdit";
import Data from "../data/Data";
import DataEdit from "../data/DataEdit";
import DataOrigins from "../data_origin/DataOrigins";
import DataOriginEdit from "../data_origin/DataOriginEdit";
import DataOriginCreate from "../data_origin/DataOriginCreate";
import Logout from "./Logout";
import DataBrowser from "@/data/DataBrowser";
import DataCreate from "@/data/DataCreate";
import DataTypeTransform from "@/transform/DataTypeTransform";
import DataTypeTransformEdit from "@/transform/DataTypeTransformEdit";
import ProjectDataInsert from "@/project/ProjectDataInsert";

export default function Home() {
    return (
        <Routes>
            <Route index element={<Dashboard />} />
            <Route path="/logout" element={<Logout />} />
            <Route path="/profile" element={<Profile />} />
            <Route path="/users" element={<Users />} />
            <Route path="/user/create" element={<UserCreate />} />
            <Route path="/user/:user_id" element={<User />} />
            <Route path="/user/:user_id/edit" element={<UserEdit />} />
            <Route path="/data-schemas" element={<DataSchemas />} />
            <Route path="/data-schema/create" element={<DataSchemaCreate />} />
            <Route
                path="/data-schema/:data_schema_id"
                element={<DataSchema />}
            />
            <Route
                path="/data-schema/:data_schema_id/edit"
                element={<DataSchemaEdit />}
            />
            <Route path="/data-types" element={<DataTypes />} />
            <Route path="/data-type/create" element={<DataTypeCreate />} />
            <Route path="/data-type/:data_type_id" element={<DataType />} />
            <Route
                path="/data-type/:data_type_id/edit"
                element={<DataTypeEdit />}
            />
            <Route path="/data-origin/create" element={<DataOriginCreate />} />
            <Route path="/data-origins" element={<DataOrigins />} />
            <Route
                path="/data-origin/:data_origin_id/edit"
                element={<DataOriginEdit />}
            />
            <Route
                path="/data-type-transforms"
                element={<DataTypeTransforms />}
            />
            <Route
                path="/data-type-transform/create"
                element={<DataTypeTransformCreate />}
            />
            <Route
                path="/data-type-transform/:transform_id"
                element={<DataTypeTransform />}
            />
            <Route
                path="/data-type-transform/:transform_id/edit"
                element={<DataTypeTransformEdit />}
            />
            <Route path="/project/create" element={<ProjectCreate />} />
            <Route path="/project/:project_id">
                <Route index element={<Project />} />
                <Route path="settings" element={<ProjectSettings />} />
                <Route path="data/create" element={<ProjectDataCreate />} />
                <Route path="data/insert" element={<ProjectDataInsert />} />
            </Route>
            <Route path="/data" element={<DataBrowser />} />
            <Route path="/data/create" element={<DataCreate />} />
            <Route path="data/:data_id" element={<Data />} />
            <Route path="data/:data_id/edit" element={<DataEdit />} />
            <Route path="*" element={<NotFound />} />
        </Routes>
    );
}
