import express from "express";
import { PlayerController } from "../controllers";
import { requiresAuthentication } from "../middleware/authentication";


const router = express.Router();

router.get("/me", requiresAuthentication, PlayerController.getMe);
router.get("/id/:userId", requiresAuthentication, PlayerController.getPlayer);
router.get("/find", requiresAuthentication, PlayerController.getPlayers);

export default router;