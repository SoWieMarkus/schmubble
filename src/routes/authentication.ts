import express from "express";
import { AuthenticationController } from "../controllers";
import { requiresClientAuthentication } from "../middleware/authentication";

const router = express.Router();

router.post("/login", AuthenticationController.login);
router.post("/admin/login", AuthenticationController.adminLogin);
router.post("/register", AuthenticationController.register);
router.get("/role", requiresClientAuthentication, AuthenticationController.getRole);

export default router;