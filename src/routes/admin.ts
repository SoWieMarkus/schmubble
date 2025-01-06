import express from "express";
import { AdminController } from "../controllers";
import { requiresAdminAuthentication } from "../middleware/authentication";


const router = express.Router();

router.post("/role", requiresAdminAuthentication, AdminController.changeUserRole);


export default router;