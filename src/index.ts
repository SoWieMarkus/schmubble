import { env, Log } from "./utils";
import app from "./app";

Log.info("Booting...");
app.listen(env.PORT, () => Log.complete(`Running on port "${env.PORT}"`));
