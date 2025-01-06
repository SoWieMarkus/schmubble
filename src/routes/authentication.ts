import express from "express";
import { AuthenticationController } from "../controllers";
import { requiresUserAuthentication } from "../middleware/authentication";

const router = express.Router();

router.post("/login", AuthenticationController.login);
router.post("/register", AuthenticationController.register);
router.get("/role", requiresUserAuthentication, AuthenticationController.getRole);

export default router;