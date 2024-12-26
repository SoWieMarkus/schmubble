import express from "express";
import { AuthenticationController } from "../controllers";

const router = express.Router();

router.post("/login", AuthenticationController.login);
router.post("/register", AuthenticationController.register);

export default router;