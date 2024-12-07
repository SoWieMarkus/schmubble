import express from "express";
import { UserController } from "../controllers";
import { requiresAuthentication } from "../middleware/authentication";

const router = express.Router();

router.get("/details", requiresAuthentication, UserController.details);
router.get("/details/:userId", requiresAuthentication, UserController.getDetailsById);

export default router;