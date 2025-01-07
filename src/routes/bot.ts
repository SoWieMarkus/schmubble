import express from "express";
import { BotController } from "../controllers";
import { requiresAdminAuthentication, requiresClientAuthentication } from "../middleware/authentication";


const router = express.Router();

router.post("/create", requiresAdminAuthentication, BotController.createBot);
router.post("/update/:botId", requiresAdminAuthentication, BotController.updateBot);
router.get("/:botId", requiresClientAuthentication, BotController.getBot);
router.get("/", requiresClientAuthentication, BotController.getBots);


export default router;