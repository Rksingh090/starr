"use client";

import { useEffect, useState } from "react";
import { 
  X, 
  CreditCard, 
  ShieldCheck, 
  AlertCircle, 
  Sparkles, 
  CheckCircle,
  HelpCircle
} from "lucide-react";
import { apiRequest } from "@/lib/api";
import { Enrollment } from "@/types";

interface PaymentModalProps {
  enrollmentId: string;
  isOpen: boolean;
  onClose: () => void;
  onSuccess: () => void;
}

export default function PaymentModal({ enrollmentId, isOpen, onClose, onSuccess }: PaymentModalProps) {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [orderData, setOrderData] = useState<any>(null);
  const [showMockGateway, setShowMockGateway] = useState(false);
  const [paymentSuccess, setPaymentSuccess] = useState(false);

  useEffect(() => {
    if (isOpen && enrollmentId) {
      initiatePayment();
    }
  }, [isOpen, enrollmentId]);

  const initiatePayment = async () => {
    try {
      setLoading(true);
      setError(null);
      setPaymentSuccess(false);
      setShowMockGateway(false);

      // 1. Call backend to create Razorpay Order
      const res = await apiRequest<any>("/payments/create-order", {
        method: "POST",
        body: JSON.stringify({ enrollment_id: enrollmentId }),
      });

      setOrderData(res);

      if (res.is_mock) {
        // If no credentials configured, show beautiful mock sandbox payment gateway
        setShowMockGateway(true);
      } else {
        // Real Razorpay setup: load script and open checkout
        loadRazorpaySDK(res);
      }
    } catch (err: any) {
      console.error("Payment initiation failed", err);
      setError(err.error || "Failed to initiate payment gateway.");
    } finally {
      setLoading(false);
    }
  };

  const loadRazorpaySDK = (data: any) => {
    const script = document.createElement("script");
    script.src = "https://checkout.razorpay.com/v1/checkout.js";
    script.async = true;
    script.onload = () => openRazorpay(data);
    script.onerror = () => setError("Failed to load payment gateway SDK.");
    document.body.appendChild(script);
  };

  const openRazorpay = (data: any) => {
    const options = {
      key: data.razorpay_key_id,
      amount: data.payment.amount * 100, // in paise
      currency: "INR",
      name: "STTAR Unified Platform",
      description: "Professional Educator Course Enrollment Fee",
      order_id: data.payment.order_id,
      handler: async function (response: any) {
        try {
          setLoading(true);
          // Verify signature on backend
          await apiRequest("/payments/verify", {
            method: "POST",
            body: JSON.stringify({
              razorpay_order_id: response.razorpay_order_id,
              razorpay_payment_id: response.razorpay_payment_id,
              razorpay_signature: response.razorpay_signature,
            }),
          });
          setPaymentSuccess(true);
          setTimeout(() => {
            onSuccess();
          }, 2000);
        } catch (err: any) {
          setError(err.error || "Payment signature verification failed.");
        } finally {
          setLoading(false);
        }
      },
      prefill: {
        name: "",
        email: "",
      },
      theme: {
        color: "#a855f7", // Purple color to match HSL styles
      },
    };

    const rzp = new (window as any).Razorpay(options);
    rzp.on("payment.failed", function (response: any) {
      setError(response.error.description || "Payment failed.");
    });
    rzp.open();
  };

  const handleSimulateSuccess = async () => {
    if (!orderData) return;
    try {
      setLoading(true);
      setError(null);

      const mockPaymentId = `pay_mock_${Math.random().toString(36).substring(2, 14)}`;
      const mockSignature = `sig_mock_${Math.random().toString(36).substring(2, 14)}`;

      // Verify mock signature on backend
      await apiRequest("/payments/verify", {
        method: "POST",
        body: JSON.stringify({
          razorpay_order_id: orderData.payment.order_id,
          razorpay_payment_id: mockPaymentId,
          razorpay_signature: mockSignature,
        }),
      });

      setPaymentSuccess(true);
      setTimeout(() => {
        onSuccess();
      }, 2000);
    } catch (err: any) {
      setError(err.error || "Failed to process sandbox payment.");
    } finally {
      setLoading(false);
    }
  };

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/85 backdrop-blur-sm p-4 animate-in fade-in duration-300">
      
      <div className="glass relative w-full max-w-md rounded-2xl border border-zinc-800 bg-zinc-950 p-6 shadow-2xl animate-in zoom-in-95 duration-200">
        
        {/* Header */}
        <div className="flex items-center justify-between border-b border-zinc-800 pb-4">
          <div className="flex items-center gap-2">
            <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary/10 text-primary">
              <CreditCard size={18} />
            </div>
            <div>
              <h3 className="font-display text-sm font-bold text-white">Course Checkout</h3>
              <p className="text-[10px] text-zinc-500">Secure payment gateway</p>
            </div>
          </div>
          <button 
            onClick={onClose}
            className="rounded-lg p-1.5 text-zinc-400 hover:bg-zinc-800 hover:text-white transition cursor-pointer"
          >
            <X size={16} />
          </button>
        </div>

        {/* State Views */}
        {loading && !showMockGateway && !paymentSuccess && (
          <div className="flex flex-col items-center justify-center py-12 space-y-4">
            <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary border-t-transparent"></div>
            <p className="text-xs text-zinc-400">Loading payment gateway credentials...</p>
          </div>
        )}

        {error && (
          <div className="mt-4 p-4 rounded-xl border border-red-500/20 bg-red-500/5 text-red-400 text-xs flex gap-2.5 items-start">
            <AlertCircle size={16} className="shrink-0 mt-0.5" />
            <div>
              <h4 className="font-bold text-white mb-0.5">Transaction Error</h4>
              <p className="text-[11px] leading-relaxed text-zinc-400">{error}</p>
              <button 
                onClick={initiatePayment}
                className="mt-2.5 text-[10px] font-bold text-primary hover:underline"
              >
                Retry Checkout
              </button>
            </div>
          </div>
        )}

        {paymentSuccess && (
          <div className="flex flex-col items-center justify-center py-12 space-y-4 text-center animate-in fade-in duration-300">
            <div className="flex h-14 w-14 items-center justify-center rounded-full bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 shadow-lg shadow-emerald-500/5">
              <CheckCircle size={32} />
            </div>
            <div className="space-y-1">
              <h3 className="font-display text-lg font-bold text-white">Payment Confirmed</h3>
              <p className="text-xs text-zinc-400 max-w-xs mx-auto">
                Your transaction has been captured. Updating your course credentials in the system...
              </p>
            </div>
          </div>
        )}

        {showMockGateway && !paymentSuccess && (
          <div className="mt-6 space-y-6 animate-in fade-in duration-300">
            
            {/* Mock Sandbox Notice */}
            <div className="p-4 rounded-xl border border-amber-500/20 bg-amber-500/5 text-amber-400 text-xs flex gap-2.5">
              <Sparkles size={16} className="shrink-0 mt-0.5" />
              <div>
                <h4 className="font-bold text-white mb-0.5">Razorpay Sandbox (Mock Mode)</h4>
                <p className="text-[10px] leading-relaxed text-zinc-400">
                  No merchant credentials were found in the env variables. STTAR Unified Platform is running in developer sandbox mode.
                </p>
              </div>
            </div>

            {/* Receipt Summary */}
            <div className="rounded-xl border border-zinc-800 bg-zinc-900/30 p-4 space-y-3.5">
              <div className="flex justify-between items-center text-xs">
                <span className="text-zinc-500">Order ID</span>
                <span className="font-mono text-white text-[11px]">{orderData?.payment?.order_id}</span>
              </div>
              <div className="flex justify-between items-center text-xs">
                <span className="text-zinc-500">Enrollment ID</span>
                <span className="font-mono text-white text-[11px] truncate max-w-[120px]">{enrollmentId}</span>
              </div>
              <div className="border-t border-zinc-800/80 pt-3 flex justify-between items-center">
                <span className="text-xs text-zinc-400 font-semibold">Total Amount</span>
                <span className="text-base font-extrabold text-white">₹{orderData?.payment?.amount?.toLocaleString("en-IN")}</span>
              </div>
            </div>

            {/* Simulation CTA */}
            <div className="space-y-3">
              <button
                onClick={handleSimulateSuccess}
                disabled={loading}
                className="w-full bg-emerald-500 hover:bg-emerald-400 text-zinc-950 text-xs font-bold py-3 rounded-xl transition cursor-pointer flex items-center justify-center gap-1.5 shadow-lg shadow-emerald-500/10"
              >
                {loading ? "Verifying..." : "Simulate Payment Success"}
              </button>
              
              <button
                onClick={() => setError("Simulated transaction refusal by sandbox user.")}
                disabled={loading}
                className="w-full bg-zinc-800 hover:bg-zinc-700 text-rose-400 text-xs font-bold py-2.5 rounded-xl transition cursor-pointer"
              >
                Simulate Payment Failure
              </button>
            </div>

            <div className="flex items-center gap-2 text-[10px] text-zinc-500 justify-center">
              <ShieldCheck size={12} />
              <span>Full SSL encryption & PCI-DSS compliance</span>
            </div>

          </div>
        )}

      </div>

    </div>
  );
}
