import express from "express";
import { BanController } from "../controllers";
import { requiresAuthentication, requiresModeratorAuthentication } from "../middleware/authentication";
import { Roles } from "../utils/role";


const router = express.Router();

router.post("/ban", requiresModeratorAuthentication, BanController.ban);
router.delete("/unban", requiresModeratorAuthentication, BanController.removeBan);
router.get("/status", requiresAuthentication(Roles.USER, true), BanController.getBanStatus);
router.get("/list/:userId", requiresModeratorAuthentication, BanController.getBansOfUser);


export default router;