import express from "express";
import { PlayerController } from "../controllers";
import { requiresAuthentication } from "../middleware/authentication";


const router = express.Router();

router.get("/me", requiresAuthentication, PlayerController.getMe);

export default router;