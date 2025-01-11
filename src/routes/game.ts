import express from "express";
import { GameController, GameRequestController } from "../controllers";
import { requiresClientAuthentication } from "../middleware/authentication";

const router = express.Router();

router.post("/request/accept", requiresClientAuthentication, GameRequestController.acceptGame);
router.post("/request/decline", requiresClientAuthentication, GameRequestController.declineGame);
router.post("/request/new", requiresClientAuthentication, GameRequestController.requestGame);

router.post("/exchange", requiresClientAuthentication, GameController.exchange);
router.post("/move", requiresClientAuthentication, GameController.move);
router.post("/pass", requiresClientAuthentication, GameController.pass);
router.post("/surrender", requiresClientAuthentication, GameController.surrender);
router.get("/state/:gameId", requiresClientAuthentication, GameController.state);


export default router;