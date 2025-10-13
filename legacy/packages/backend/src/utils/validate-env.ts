import "dotenv/config";
import dotenv from "dotenv";

dotenv.config({ path: "../../.env" });

import { cleanEnv, port, str } from "envalid";

export default cleanEnv(process.env, {
	PORT: port(),
	DATABASE_URL: str(),
	JWT_SECRET: str(),
	ADMIN_USERNAME: str(),
	ADMIN_PASSWORD: str(),
	ADMIN_EMAIL: str(),
});
