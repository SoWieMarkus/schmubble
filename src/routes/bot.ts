import express from "express";
import { BotController } from "../controllers";
import { requiresAdminAuthentication, requiresUserAuthentication } from "../middleware/authentication";


const router = express.Router();

router.post("/create", requiresAdminAuthentication, BotController.createBot);
router.post("/update/:botId", requiresAdminAuthentication, BotController.updateBot);
router.get("/:botId", requiresUserAuthentication, BotController.getBot);
router.get("/", requiresUserAuthentication, BotController.getBots);


export default router;