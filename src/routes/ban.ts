import express from "express";
import { BanController } from "../controllers";
import { requiresModeratorAuthentication, requiresUserAllowBanAuthentication } from "../middleware/authentication";


const router = express.Router();

router.post("/ban", requiresModeratorAuthentication, BanController.ban);
router.delete("/unban", requiresModeratorAuthentication, BanController.removeBan);
router.get("/status", requiresUserAllowBanAuthentication, BanController.getBanStatus);
router.get("/list/:userId", requiresModeratorAuthentication, BanController.getBansOfUser);


export default router;