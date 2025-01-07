import express from "express";
import { AdminController } from "../controllers";
import { requiresAdminAuthentication, requiresModeratorAuthentication } from "../middleware/authentication";


const router = express.Router();

router.post("/role", requiresAdminAuthentication, AdminController.changeUserRole);
router.get("/user/:userId", requiresModeratorAuthentication, AdminController.getUserDetails);

export default router;