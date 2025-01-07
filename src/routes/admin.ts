import express from "express";
import { AdminController } from "../controllers";
import { requiresAdminAuthentication, requiresModeratorAuthentication } from "../middleware/authentication";


const router = express.Router();

router.post("/role", requiresAdminAuthentication, AdminController.changeUserRole);
router.get("/users/:userId", requiresModeratorAuthentication, AdminController.getUserDetails);
router.get("/users", requiresModeratorAuthentication, AdminController.getUsers);

export default router;