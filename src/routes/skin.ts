import express from "express";
import { SkinController } from "../controllers";
import { requiresAuthentication } from "../middleware/authentication";


const router = express.Router();

router.get("/front/:skinId", SkinController.getSkinFront);
router.get("/back/:skinId", SkinController.getSkinBack);
router.get("/:skinId", requiresAuthentication, SkinController.getSkin);

router.post("/add", requiresAuthentication, SkinController.addSkin);
router.delete("/delete/:skinId", requiresAuthentication, SkinController.deleteSkin);

export default router;