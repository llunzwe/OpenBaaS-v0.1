pub mod common {
    pub mod v1 {
        include!("../common/v1/common.v1.rs");
    }
}
pub mod control {
    pub mod bridge {
        pub mod v1 {
            include!("../control/bridge/v1/control.bridge.v1.rs");
        }
    }
    pub mod clm {
        pub mod v1 {
            include!("../control/clm/v1/control.clm.v1.rs");
        }
    }
    pub mod compliance {
        pub mod v1 {
            include!("../control/compliance/v1/control.compliance.v1.rs");
        }
    }
    pub mod factory {
        pub mod v1 {
            include!("../control/factory/v1/control.factory.v1.rs");
        }
    }
    pub mod gateway {
        pub mod v1 {
            include!("../control/gateway/v1/control.gateway.v1.rs");
        }
    }
    pub mod oracle {
        pub mod v1 {
            include!("../control/oracle/v1/control.oracle.v1.rs");
        }
    }
    pub mod policy {
        pub mod v1 {
            include!("../control/policy/v1/control.policy.v1.rs");
        }
    }
    pub mod tis {
        pub mod v1 {
            include!("../control/tis/v1/control.tis.v1.rs");
        }
    }
}
pub mod data {
    pub mod fabric {
        pub mod v1 {
            include!("../data/fabric/v1/data.fabric.v1.rs");
        }
    }
}
pub mod events {
    pub mod v1 {
        include!("../events/v1/events.v1.rs");
    }
}
pub mod shared {
    pub mod v1 {
        include!("../shared/v1/shared.v1.rs");
    }
}
