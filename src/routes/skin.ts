import express from "express";
import { SkinController } from "../controllers";
import { requiresAdminAuthentication, requiresUserAuthentication } from "../middleware/authentication";


const router = express.Router();

router.get("/front/:skinId", SkinController.getSkinFront);
router.get("/back/:skinId", SkinController.getSkinBack);
router.get("/:skinId", requiresUserAuthentication, SkinController.getSkin);

router.post("/add", requiresAdminAuthentication, SkinController.addSkin);
router.delete("/delete/:skinId", requiresAdminAuthentication, SkinController.deleteSkin);

export default router;