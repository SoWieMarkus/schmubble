import express from "express";
import { PlayerController } from "../controllers";
import { requiresClientAuthentication, requiresUserAllowBanAuthentication } from "../middleware/authentication";


const router = express.Router();

router.get("/me", requiresUserAllowBanAuthentication, PlayerController.getMe);
router.get("/id/:userId", requiresClientAuthentication, PlayerController.getPlayer);
router.get("/find", requiresClientAuthentication, PlayerController.getPlayers);

router.post("/update", requiresClientAuthentication, PlayerController.updatePlayer);

export default router;