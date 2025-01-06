import express from "express";
import { PlayerController } from "../controllers";
import { requiresUserAuthentication } from "../middleware/authentication";


const router = express.Router();

router.get("/me", requiresUserAuthentication, PlayerController.getMe);
router.get("/id/:userId", requiresUserAuthentication, PlayerController.getPlayer);
router.get("/find", requiresUserAuthentication, PlayerController.getPlayers);

router.post("/update", requiresUserAuthentication, PlayerController.updatePlayer);

export default router;